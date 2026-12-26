// Template reads the templates of the tree's files/: the paths each target
// receives with the values each takes, a file as one target receives it, and
// the markers of the shared mise lock.
//
//	scripts/go.sh template rows [NAME...]
//	scripts/go.sh template is-template PATH
//	scripts/go.sh template render PATH [KEY=VALUE...]
//	scripts/go.sh template annotate FRAGMENT LOCK
//	scripts/go.sh template strip FILE
//
// rows prints a row per path each target, or each NAME alone, receives: the
// target's name, the path in files/, then the KEY=VALUE pairs its template
// takes, a space in a VALUE spelled %20 so the row splits on spaces. A
// template's pairs are repo=<name>, then the target's `values`, then the
// path's own; a path that is no template and has no values of its own gets
// none. A NAME that is no target fails, naming it.
//
// is-template exits 0 when files/PATH carries a shared: marker or __repo__,
// 1 when it carries neither, and 2 when it cannot be read.
//
// render prints files/PATH as one target receives it. A template marks lines
// with `shared:if KEY` or `shared:unless KEY` up to `shared:endif`, kept when
// KEY is set or unset, or with `shared:if KEY=VALUE[,VALUE...]`, kept when KEY
// has one of those values; an optional `shared:else` keeps the lines up to
// `shared:endif` when the block's own lines go. Each marker is a `#` comment
// line, or `<!-- -->` in Markdown. A template spells a value __KEY__, and
// `repo` is the target's name. The marker lines never reach the target, and a
// VALUE's %20 is a space. A file with neither markers nor values prints as it
// is; a `shared:else` or `shared:endif` outside a block, a second
// `shared:else` in one, or a block the file never closes, fails.
//
// annotate prints the mise lock LOCK with each tool's entry inside the
// markers its key has in the unrendered fragment FRAGMENT. It fails on a
// `shared:else` in the fragment, which an entry could not follow, and on an
// entry the fragment does not list. strip prints FILE without its `#` marker
// lines.
//
// $CI_SHARED_DIR is the tree holding repos/ and files/. A failure prints its
// reason on stderr and nothing on stdout.
package main

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	statusOK     = 0
	statusFailed = 1
	statusUsage  = 2
	// is-template's statuses besides statusOK.
	statusNoTemplate = 1
	statusUnreadable = 2
	// first is a list's first item, afterName where a program's own arguments
	// start.
	first     = 0
	afterName = 1
	// none is the length of an empty list, one and two of the shortest.
	none = 0
	one  = 1
	two  = 2
	// unbounded is a command's most arguments when it takes any number.
	unbounded = math.MaxInt
	// newline ends a line.
	newline = "\n"
	usage   = "usage: CI_SHARED_DIR=DIR template rows [NAME...] | is-template PATH" +
		" | render PATH [KEY=VALUE...] | annotate FRAGMENT LOCK | strip FILE"
)

// errUsage is a call the program does not take.
var errUsage = errors.New(usage)

// exitError is a failure that exits with its own status, printing its lines.
type exitError struct {
	status int
	lines  []string
}

func (e *exitError) Error() string { return strings.Join(e.lines, newline) }

func fail(status int, lines ...string) error { return &exitError{status: status, lines: lines} }

// command is what one call does with its arguments and the tree, and how
// many arguments it takes.
type command struct {
	least, most int
	run         func(root string, args []string) (string, error)
}

func commands() map[string]command {
	return map[string]command{
		"rows":        {least: none, most: unbounded, run: rows},
		"is-template": {least: one, most: one, run: checkTemplate},
		"render":      {least: one, most: unbounded, run: renderFile},
		"annotate": {least: two, most: two, run: func(_ string, args []string) (string, error) {
			return annotate(args[first], args[afterName])
		}},
		"strip": {least: one, most: one, run: func(_ string, args []string) (string, error) {
			return strip(args[first])
		}},
	}
}

func main() {
	os.Exit(run(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), os.Stdout, os.Stderr))
}

// run carries out the call on the tree at root and is the program's status.
func run(args []string, root string, stdout, stderr io.Writer) int {
	out, err := dispatch(args, root)

	var exited *exitError

	switch {
	case errors.Is(err, errUsage):
		return complain(stderr, statusUsage, usage)
	case errors.As(err, &exited):
		return complain(stderr, exited.status, exited.Error())
	case err != nil:
		return complain(stderr, statusFailed, err.Error())
	default:
	}

	_, err = io.WriteString(stdout, out)
	if err != nil {
		return complain(stderr, statusFailed, fmt.Sprintf("stdout: %v", err))
	}

	return statusOK
}

// dispatch is what the call prints.
func dispatch(args []string, root string) (string, error) {
	if root == "" || len(args) == none {
		return "", errUsage
	}

	called, known := commands()[args[first]]
	rest := args[afterName:]

	if !known || len(rest) < called.least || len(rest) > called.most {
		return "", errUsage
	}

	return called.run(root, rest)
}

// shared is the file at path under the tree's files/.
func shared(root, path string) string { return filepath.Join(root, "files", path) }

// checkTemplate is is-template's answer for files/PATH: nil for a template.
func checkTemplate(root string, args []string) (string, error) {
	data, err := os.ReadFile(shared(root, args[first]))
	if err != nil {
		return "", fail(statusUnreadable, err.Error())
	}

	if !isTemplate(data) {
		return "", fail(statusNoTemplate)
	}

	return "", nil
}

// complain prints the message as a line, unless it is empty, and is the status
// given, or a failure's where it can't be printed.
func complain(stderr io.Writer, status int, message string) int {
	if message == "" {
		return status
	}

	_, err := io.WriteString(stderr, message+newline)
	if err != nil {
		return statusFailed
	}

	return status
}

// lines are the data's lines as awk and grep read them: each without its
// newline, and a last line that lacks one still a line.
func lines(data []byte) []string {
	if len(data) == none {
		return nil
	}

	return strings.Split(strings.TrimSuffix(string(data), newline), newline)
}
