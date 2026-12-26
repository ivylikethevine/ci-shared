package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"ci-shared/scripts/go/internal/cli"
)

// pathReport is what one path's lines of the report are read with.
type pathReport struct {
	call   *options
	tree   string
	path   string
	read   *reader
	rankOf func(string) int
}

// grouping is the blobs of one path, in the order of the names, and the
// checkouts holding each.
type grouping struct {
	blobs   []string
	holders map[string][]string
}

func groups(names []string, held map[string]string) grouping {
	found := grouping{blobs: nil, holders: map[string][]string{}}

	for _, name := range names {
		blob, holds := held[name]
		if !holds {
			continue
		}

		if found.holders[blob] == nil {
			found.blobs = append(found.blobs, blob)
		}

		found.holders[blob] = append(found.holders[blob], name)
	}

	return found
}

// reference is the blob the others are scored against: the one most
// checkouts hold, then the one whose first holder ranks first.
func (scope *pathReport) reference(found *grouping) string {
	best := found.blobs[first]

	for _, blob := range found.blobs[one:] {
		more, as := found.holders[blob], found.holders[best]
		if len(more) > len(as) ||
			len(more) == len(as) && scope.rankOf(more[first]) < scope.rankOf(as[first]) {
			best = blob
		}
	}

	return best
}

func (scope *pathReport) copyOf(name string) []byte {
	return scope.read.read(filepath.Join(scope.call.root, name, scope.path)).data
}

// reportPath prints the path's groups, unless it is one group already in
// files/ and --all was not given.
func reportPath(scope *pathReport, names []string, held map[string]string, stdout *cli.Writer) {
	found := groups(names, held)

	shared := isFile(filepath.Join(scope.tree, "files", scope.path))
	if len(found.blobs) == one && shared && !scope.call.showAll {
		return
	}

	best := scope.reference(&found)
	reference := scope.copyOf(found.holders[best][first])

	tag := ""
	if shared {
		tag = " (files/)"
	}

	stdout.Print(scope.path + tag)

	group := func(blob, note string) {
		holders := strings.Join(found.holders[blob], " ")
		stdout.Print(fmt.Sprintf("  %s  %s  [%s]", blob, holders, note))
	}

	group(best, fmt.Sprintf("reference, %d lines", len(splitLines(string(reference), byteBreaks))))

	// the other groups by their holders
	others := slices.DeleteFunc(found.blobs, func(blob string) bool { return blob == best })
	slices.SortFunc(others, func(left, right string) int {
		return slices.Compare(found.holders[left], found.holders[right])
	})

	for _, blob := range others {
		group(blob, difference(reference, scope.copyOf(found.holders[blob][first])))
	}
}
