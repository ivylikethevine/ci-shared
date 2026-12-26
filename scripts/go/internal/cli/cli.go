// Package cli holds what the programs that run long share at their edges:
// output a line at a time that keeps the first write that failed, so a run
// goes on and its status says so, and flags read wherever they sit among the
// positional arguments.
package cli

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
)

// A program's exit statuses.
const (
	StatusOK     = 0
	StatusFailed = 1
	StatusUsage  = 2
)

const (
	// none is the length of an empty list.
	none = 0
	// first is a list's first item, afterFirst where the rest start.
	first      = 0
	afterFirst = 1
)

// Writer prints lines to a stream, keeping the first write that failed.
type Writer struct {
	out io.Writer
	Err error
}

// NewWriter is a Writer to the stream.
func NewWriter(out io.Writer) *Writer { return &Writer{out: out, Err: nil} }

// Print writes the line and a newline.
func (w *Writer) Print(line string) {
	_, err := io.WriteString(w.out, line+"\n")
	w.Err = cmp.Or(w.Err, err)
}

// Parse reads the set's flags wherever they sit among the arguments, and is
// the arguments that are not flags, in their order.
func Parse(set *flag.FlagSet, args []string) ([]string, error) {
	set.SetOutput(io.Discard)

	var positional []string

	for {
		err := set.Parse(args)
		if err != nil {
			return nil, fmt.Errorf("arguments: %w", err)
		}

		if set.NArg() == none {
			return positional, nil
		}

		positional = append(positional, set.Arg(first))
		args = set.Args()[afterFirst:]
	}
}

// Refuse answers a call the program does not take, and is its status: -h
// prints the usage on stdout, and any other refusal prints its reason and
// the usage on stderr.
func Refuse(err error, usage string, stdout, stderr *Writer) int {
	if errors.Is(err, flag.ErrHelp) {
		stdout.Print(usage)

		return Finish(stdout, stderr, StatusOK)
	}

	stderr.Print(err.Error())
	stderr.Print(usage)

	return Finish(stdout, stderr, StatusUsage)
}

// Finish is the program's status: the one given, or a failure's when a write
// failed, which stderr names when it was stdout's.
func Finish(stdout, stderr *Writer, status int) int {
	if stdout.Err != nil {
		stderr.Print(fmt.Sprintf("stdout: %v", stdout.Err))
	}

	if errors.Join(stdout.Err, stderr.Err) != nil {
		return StatusFailed
	}

	return status
}
