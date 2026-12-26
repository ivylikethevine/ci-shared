// Config reads and validates every repos/<name>.toml (internal/repos says
// what an entry holds), and prints them as one JSON list, sorted by name.
//
//	scripts/go.sh config          the targets
//	scripts/go.sh config --self   this repository's own entry, or null
//
// $CI_SHARED_DIR is the tree holding repos/, files/ and rulesets/, which
// go.sh sets to this checkout where the caller has not. Any problem in any
// file prints one line per problem to stderr and exits 1 with nothing on
// stdout, so no caller acts on a partial or misread config.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"ci-shared/scripts/go/internal/repos"
)

const (
	statusOK     = 0
	statusFailed = 1
	statusUsage  = 2
	// afterName is where a program's own arguments start.
	afterName = 1
	// none is the length of an empty list.
	none = 0
	// newline ends a line.
	newline = "\n"
	// selfOption asks for this repository's own entry.
	selfOption = "--self"
)

func main() {
	os.Exit(run(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), os.Stdout, os.Stderr))
}

// run prints the entries of the tree at root and is the program's status.
func run(args []string, root string, stdout, stderr io.Writer) int {
	own := slices.Equal(args, []string{selfOption})
	if root == "" || len(args) > none && !own {
		return complain(stderr, statusUsage, "usage: CI_SHARED_DIR=DIR config [--self]")
	}

	targets, self, problems := repos.Read(root)
	if len(problems) > none {
		return complain(stderr, statusFailed, problems...)
	}

	var printed any = targets
	if own {
		printed = self
	}

	err := json.NewEncoder(stdout).Encode(printed)
	if err != nil {
		return complain(stderr, statusFailed, fmt.Sprintf("stdout: %v", err))
	}

	return statusOK
}

// complain prints the lines and is the status given, or a failure's where
// they can't be printed.
func complain(stderr io.Writer, status int, lines ...string) int {
	_, err := io.WriteString(stderr, strings.Join(lines, newline)+newline)
	if err != nil {
		return statusFailed
	}

	return status
}
