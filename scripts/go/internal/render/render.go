// Package render renders files/ as one target receives it: a template's
// blocks kept or dropped by the target's values and its values spelled out,
// and which paths a target receives as templates.
//
// A template marks lines with `shared:if KEY` or `shared:unless KEY` up to
// `shared:endif`, kept when KEY is set or unset, or with `shared:if
// KEY=VALUE[,VALUE...]`, kept when KEY has one of those values; an optional
// `shared:else` keeps the lines up to `shared:endif` when the block's own
// lines go. Each marker is a `#` comment line, or `<!-- -->` in Markdown. A
// template spells a value __KEY__, and `repo` is the target's name. The
// marker lines never reach the target. A `shared:else` or `shared:endif`
// outside a block, a second `shared:else` in one, or a block the file never
// closes, fails.
package render

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
)

const (
	// RepoKey is the value set by nothing but the target's name.
	RepoKey = "repo"
	// placeholder is what a template spells a value's key between.
	placeholder = "__"
	// unless is the opening marker whose lines go when its key holds.
	unless = "unless"
	// firstLine is a file's first line's number, and outermost a block's
	// depth with none around it.
	firstLine = 1
	outermost = 1
	// none is an empty count.
	none = 0
	// newline ends a line.
	newline = "\n"
	// the opening marker's groups.
	groupKind         = 1
	groupKey          = 2
	groupAlternatives = 3
)

var (
	// anyMarker starts a line that opens, turns or closes a block: a `#`
	// comment, or `<!-- -->` in Markdown.
	anyMarker = regexp.MustCompile(`^\s*(?:# |<!-- )shared:(?:if|unless|else|endif)`)
	// openMarker is a block's opening line: its kind, its key and, when it
	// names them, the values it holds for.
	openMarker = regexp.MustCompile(
		`^\s*(?:# |<!-- )shared:(if|unless) ([A-Za-z_]+)(?:=(\S+))?(?: -->)?\s*$`)
	elseMarker = regexp.MustCompile(`^\s*(?:# |<!-- )shared:else(?: -->)?\s*$`)
	endMarker  = regexp.MustCompile(`^\s*(?:# |<!-- )shared:endif(?: -->)?\s*$`)

	errElseOutside  = errors.New("shared:else outside a block")
	errElseRepeated = errors.New("shared:else repeated in one block")
	errEndOutside   = errors.New("shared:endif outside a block")
	errUnclosed     = errors.New("block never closed by a shared:endif")
)

// Lines are the data's lines as awk and grep read them: each without its
// newline, and a last line that lacks one still a line.
func Lines(data []byte) []string {
	if len(data) == none {
		return nil
	}

	return strings.Split(strings.TrimSuffix(string(data), newline), newline)
}

// IsTemplate is whether the file's data carries a marker or __repo__.
func IsTemplate(data []byte) bool {
	return bytes.Contains(data, []byte(placeholder+RepoKey+placeholder)) ||
		slices.ContainsFunc(Lines(data), anyMarker.MatchString)
}

// Render is the template's lines a target with those values keeps, its
// values spelled out; name starts the line of a problem.
func Render(name string, data []byte, values map[string]string) (string, error) {
	open := blocks{
		depth: none, at: none, drops: map[int]bool{}, turned: map[int]bool{}, opened: map[int]int{},
	}
	keys := slices.Sorted(maps.Keys(values))
	kept := []string{}

	for index, line := range Lines(data) {
		open.at = index + firstLine

		keep, err := open.read(line, values)
		if err != nil {
			return "", fmt.Errorf("%s:%d: %w", name, open.at, err)
		}

		if keep {
			kept = append(kept, spell(line, keys, values)+newline)
		}
	}

	// the innermost block left open, at its opening line
	if open.depth > none {
		return "", fmt.Errorf("%s:%d: %w", name, open.opened[open.depth], errUnclosed)
	}

	return strings.Join(kept, ""), nil
}

// spell is the line with the values of those keys spelled out.
func spell(line string, keys []string, values map[string]string) string {
	for _, key := range keys {
		line = strings.ReplaceAll(line, placeholder+key+placeholder, values[key])
	}

	return line
}

// keeps is whether an opening marker's lines stay, given the values: `if`
// keeps them where its key is set, or holds one of the values it names, and
// `unless` where not.
func keeps(found []string, values map[string]string) bool {
	value, holds := values[found[groupKey]]

	if alternatives := found[groupAlternatives]; alternatives != "" {
		holds = holds && slices.Contains(strings.Split(alternatives, ","), value)
	}

	return holds != (found[groupKind] == unless)
}

// blocks are the blocks open at line at, by depth from 1: whether each drops
// its lines, whether it has turned at its `shared:else`, and the line it
// opened on.
type blocks struct {
	depth  int
	at     int
	drops  map[int]bool
	turned map[int]bool
	opened map[int]int
}

// read takes in the template's next line and is whether a target keeps it:
// never a marker, and no line an open block drops.
func (b *blocks) read(line string, values map[string]string) (bool, error) {
	if found := openMarker.FindStringSubmatch(line); found != nil {
		b.depth++
		b.drops[b.depth] = !keeps(found, values)
		b.turned[b.depth] = false
		b.opened[b.depth] = b.at

		return false, nil
	}

	if elseMarker.MatchString(line) {
		return false, b.turn()
	}

	if endMarker.MatchString(line) {
		if b.depth == none {
			return false, errEndOutside
		}

		b.depth--

		return false, nil
	}

	return !b.dropping(), nil
}

// turn flips the innermost block at its `shared:else`.
func (b *blocks) turn() error {
	switch {
	case b.depth == none:
		return errElseOutside
	case b.turned[b.depth]:
		return errElseRepeated
	default:
	}

	b.turned[b.depth] = true
	b.drops[b.depth] = !b.drops[b.depth]

	return nil
}

// dropping is whether any open block drops the line.
func (b *blocks) dropping() bool {
	for depth := outermost; depth <= b.depth; depth++ {
		if b.drops[depth] {
			return true
		}
	}

	return false
}
