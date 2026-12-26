// Near-census lists every tracked path two or more local checkouts hold at
// the same place and how alike their copies are, to find files that could
// become shared or templated.
//
//	scripts/go.sh near-census [--min N] [--all] [--normalize] [ROOT] [REPO...]
//
// ROOT holds one checkout per repos/<name>.toml (default: the parent of
// $CI_SHARED_DIR, which go.sh sets to this checkout); REPO names restrict the
// set. Each path prints with its content groups (short blob, the
// repositories holding it) and, for paths with more than one group, the
// differing line count of each group against the largest group's copy, with
// the maturity order say-hi > sharerr-rs > instadroid breaking ties, scored
// as Python's difflib scores lines. --min N skips paths held by fewer than N
// checkouts (default 2); --all also prints byte-identical paths already in
// files/; --normalize compares after replacing each repos/<name>.toml's name
// and a few short forms with __name__, so a file that differs only by project
// name scores as identical. Output is plain text; redirect it under local/.
package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha1" //nolint:gosec // git's blob id, not a check of anything
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"ci-shared/scripts/go/internal/cli"
)

const (
	usage = "usage: near-census [--min N] [--all] [--normalize] [ROOT] [REPO...]"
	// defaultMinimum is the fewest checkouts a path is listed from.
	defaultMinimum = 2
	// shortBlob is how much of a blob id a group prints.
	shortBlob = 7
	// afterName is where a program's own arguments start, and first a list's
	// first item.
	afterName = 1
	first     = 0
	// folded is what --normalize puts in place of a project's name.
	folded = "__name__"
)

// errMinimum is a --min with no count after it.
var errMinimum = errors.New("--min takes a count")

// maturity is the order of the targets most worth following, first first.
func maturity() []string {
	return []string{"say-hi", "sharerr-rs", "instadroid", "python-constricter", "homebrew-tap"}
}

// spellings are the short forms a target's own name does not cover.
func spellings() []string { return []string{"constricter", "sayhi", "sharerr"} }

// options are what a call asks for.
type options struct {
	minimum int
	showAll bool
	// pattern is the names --normalize folds, or nil without it.
	pattern *regexp.Regexp
	root    string
	names   []string
}

// copied is one copy: its short blob and its bytes.
type copied struct {
	blob string
	data []byte
}

func main() {
	os.Exit(census(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"),
		cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// census prints the report the arguments ask for, and is the program's
// status.
func census(args []string, tree string, stdout, stderr *cli.Writer) int {
	targets, err := listTargets(tree)
	if err == nil {
		var call options

		call, err = parse(args, tree, targets)
		if err != nil {
			return cli.Refuse(err, usage, stdout, stderr)
		}

		err = report(&call, tree, stdout)
	}

	return cli.Finish(stdout, stderr, failed(err, stderr))
}

// failed prints the error, and is the status it gives.
func failed(err error, stderr *cli.Writer) int {
	if err == nil {
		return cli.StatusOK
	}

	stderr.Print(err.Error())

	return cli.StatusFailed
}

// listTargets is the names of the tree's repos/<name>.toml, sorted.
func listTargets(tree string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(tree, "repos"))
	if err != nil {
		return nil, fmt.Errorf("repos: %w", err)
	}

	var names []string

	for _, entry := range entries {
		name, isToml := strings.CutSuffix(entry.Name(), ".toml")
		if isToml && !strings.HasPrefix(name, "_") {
			names = append(names, name)
		}
	}

	return names, nil
}

// namePattern matches every target's name and short form, longest first so
// a short form never leaves the rest of a full name behind, a "-" matching
// "_" too.
func namePattern(targets []string) *regexp.Regexp {
	names := slices.Concat(targets, spellings())
	slices.SortStableFunc(names, func(left, right string) int {
		return cmp.Compare(len(right), len(left))
	})

	quoted := make([]string, first, len(names))
	for _, name := range names {
		quoted = append(quoted, strings.ReplaceAll(regexp.QuoteMeta(name), "-", "[-_]"))
	}

	return regexp.MustCompile("(?i)" + strings.Join(quoted, "|"))
}

// minimumAt is the count after the --min at place.
func minimumAt(args []string, place int) (int, error) {
	count, err := strconv.Atoi(strings.Join(args[place+afterName:min(place+afterName+afterName,
		len(args))], ""))
	if err != nil {
		return count, fmt.Errorf("%w: %w", errMinimum, err)
	}

	return count, nil
}

func parse(args []string, tree string, targets []string) (options, error) {
	call := options{minimum: defaultMinimum, showAll: false, pattern: nil, root: "", names: nil}

	var rest []string

	for place := first; place < len(args); place++ {
		var err error

		switch args[place] {
		case "--min":
			call.minimum, err = minimumAt(args, place)
			place++
		case "--all":
			call.showAll = true
		case "--normalize":
			call.pattern = namePattern(targets)
		default:
			rest = append(rest, args[place])
		}

		if err != nil {
			return call, err
		}
	}

	call.place(rest, tree, targets)

	return call, nil
}

// place takes the ROOT the arguments give, when the first is a folder, or
// the tree's parent, and the REPO names after it, or every target.
func (call *options) place(rest []string, tree string, targets []string) {
	call.root = filepath.Dir(tree)
	if len(rest) > first && isDir(rest[first]) {
		call.root, rest = rest[first], rest[afterName:]
	}

	call.names = rest
	if len(rest) == first {
		call.names = targets
	}
}

func isDir(path string) bool {
	info, err := os.Stat(path) //nolint:gosec // a checkout's path, only looked at

	return err == nil && info.IsDir()
}

func isFile(path string) bool {
	info, err := os.Stat(path) //nolint:gosec // a checkout's path, only looked at

	return err == nil && info.Mode().IsRegular()
}

// reader reads the copies, keeping the first read that failed.
type reader struct {
	pattern *regexp.Regexp
	err     error
}

// read is a copy, folded by the pattern when there is one and the copy is
// text; its blob is git's blob id, or the hash of the folded bytes alone.
func (r *reader) read(path string) copied {
	//nolint:gosec // a tracked file of a checkout, read as data
	data, err := os.ReadFile(path)
	r.err = cmp.Or(r.err, err)

	hashed := data

	switch {
	case r.pattern == nil:
		hashed = slices.Concat([]byte(fmt.Sprintf("blob %d\x00", len(data))), data)
	case utf8.Valid(data):
		data = r.pattern.ReplaceAllLiteral(data, []byte(folded))
		hashed = data
	default:
	}

	sum := sha1.Sum(hashed) //nolint:gosec // git's blob id, not a check of anything

	return copied{blob: hex.EncodeToString(sum[:])[:shortBlob], data: data}
}

// tracked is the checkout's tracked paths that are files.
func (r *reader) tracked(checkout string) []string {
	var listed, complaint bytes.Buffer

	//nolint:gosec // git's own arguments: no shell reads the checkout's path
	cmd := exec.CommandContext(context.Background(), "git", "-C", checkout, "ls-files")
	cmd.Stdout = &listed
	cmd.Stderr = &complaint
	err := cmd.Run()
	r.err = cmp.Or(r.err, wrapGit(checkout, err, complaint.String()))

	var paths []string

	for path := range strings.SplitSeq(strings.TrimSuffix(listed.String(), "\n"), "\n") {
		if err == nil && isFile(filepath.Join(checkout, path)) {
			paths = append(paths, path)
		}
	}

	return paths
}

// wrapGit is git's failure in the checkout, with what it printed, or nil.
func wrapGit(checkout string, err error, printed string) error {
	if err == nil {
		return nil
	}

	return fmt.Errorf("%s: git ls-files: %w: %s", checkout, err, strings.TrimSpace(printed))
}

// collect is each tracked path's blob in each named checkout, so no copy
// stays in memory.
func collect(call *options, names []string, read *reader) map[string]map[string]string {
	copies := map[string]map[string]string{}

	for _, name := range names {
		checkout := filepath.Join(call.root, name)
		for _, path := range read.tracked(checkout) {
			if copies[path] == nil {
				copies[path] = map[string]string{}
			}

			copies[path][name] = read.read(filepath.Join(checkout, path)).blob
		}
	}

	return copies
}

// ranking is each name's place in the maturity order, a name outside it
// after them all.
func ranking() func(string) int {
	rank := map[string]int{}
	for place, name := range maturity() {
		rank[name] = place
	}

	return func(name string) int {
		place, ranked := rank[name]
		if !ranked {
			place = len(rank)
		}

		return place
	}
}

// checkouts is the names that have a checkout under root, in maturity order.
func checkouts(root string, names []string, rankOf func(string) int) []string {
	var found []string

	for _, name := range names {
		if isDir(filepath.Join(root, name, ".git")) {
			found = append(found, name)
		}
	}

	slices.SortStableFunc(found, func(left, right string) int {
		return cmp.Compare(rankOf(left), rankOf(right))
	})

	return found
}

// report prints the report, and is the first copy it could not read.
func report(call *options, tree string, stdout *cli.Writer) error {
	rankOf := ranking()
	names := checkouts(call.root, call.names, rankOf)
	read := &reader{pattern: call.pattern, err: nil}

	copies := collect(call, names, read)
	if read.err != nil {
		return read.err
	}

	for _, path := range slices.Sorted(maps.Keys(copies)) {
		if len(copies[path]) >= call.minimum {
			scope := &pathReport{call: call, tree: tree, path: path, read: read, rankOf: rankOf}
			reportPath(scope, names, copies[path], stdout)
		}
	}

	return read.err
}
