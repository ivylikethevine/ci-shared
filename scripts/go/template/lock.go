package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"

	"ci-shared/scripts/go/internal/render"
)

const (
	// endBlock closes a block of the lock.
	endBlock = "# shared:endif" + newline
	// spaces are the characters \s matches.
	spaces = " \t\n\f\r"
	// the headers of a tool's table in the fragment and its entry in the lock.
	toolTable = "[tools."
	toolEntry = "[[tools."
)

var (
	// The fragment's markers, each a `#` comment.
	fragmentElse = regexp.MustCompile(`^\s*# shared:else`)
	fragmentOpen = regexp.MustCompile(`^\s*# shared:(?:if|unless)`)
	fragmentEnd  = regexp.MustCompile(`^\s*# shared:endif`)
	stripped     = regexp.MustCompile(`^\s*# shared:(?:if|unless|else|endif)`)
	// toolLine sets a tool's version in the fragment's [tools] table.
	toolLine = regexp.MustCompile(`^[^#\s][^=]*=`)
	// tableEnd closes a table's header, and entryEnd an array table's.
	tableEnd = regexp.MustCompile(`\]\s*$`)
	entryEnd = regexp.MustCompile(`\]\]\s*$`)

	errElseInFragment = errors.New("shared:else has no place in the fragment")
	errUnlisted       = errors.New("which the fragment does not list")
)

// condition is a tool's place in the fragment: the marker lines opening the
// blocks its key sits in, a line each, and how many.
type condition struct {
	opening string
	depth   int
}

// annotate is the lock with each tool's entry inside the markers its key has
// in the fragment.
func annotate(fragment, lock string) (string, error) {
	text, err := os.ReadFile(fragment) //nolint:gosec // the caller names the file to read
	if err != nil {
		return "", fmt.Errorf("annotate: %w", err)
	}

	places, err := conditions(fragment, text)
	if err != nil {
		return "", err
	}

	text, err = os.ReadFile(lock) //nolint:gosec // the caller names the file to read
	if err != nil {
		return "", fmt.Errorf("annotate: %w", err)
	}

	marked := markedLock{places: places, out: []string{}, blanks: none, shut: none}
	for _, line := range render.Lines(text) {
		err = marked.add(line)
		if err != nil {
			return "", err
		}
	}

	return marked.end(), nil
}

// markedLock is the lock annotated up to a line: blank lines are held until
// the next line, so an entry's markers come before the blank lines above it,
// and shut is how many blocks are open.
type markedLock struct {
	places       map[string]condition
	out          []string
	blanks, shut int
}

func (m *markedLock) add(line string) error {
	if line == "" {
		m.blanks++

		return nil
	}

	if header, isEntry := strings.CutPrefix(line, toolEntry); isEntry {
		key := entryEnd.ReplaceAllString(header, "")

		place, listed := m.places[key]
		if !listed {
			return fmt.Errorf("the lock holds %s, %w", key, errUnlisted)
		}

		m.out = append(m.out, strings.Repeat(endBlock, max(m.shut, none)), place.opening)
		m.shut = place.depth
	}

	m.out = append(m.out, strings.Repeat(newline, m.blanks), line, newline)
	m.blanks = none

	return nil
}

// end is the whole annotated lock, its last blocks closed.
func (m *markedLock) end() string {
	m.out = append(m.out, strings.Repeat(newline, m.blanks),
		strings.Repeat(endBlock, max(m.shut, none)))

	return strings.Join(m.out, "")
}

// conditions are each tool's place in the fragment, by its key: a line of
// its [tools] table, or a [tools.<key>] table of its own. name starts the
// line of a problem.
func conditions(name string, text []byte) (map[string]condition, error) {
	found := map[string]condition{}
	walk := fragmentWalk{depth: none, opening: map[int]string{}, inTools: false}

	for index, line := range render.Lines(text) {
		if fragmentElse.MatchString(line) {
			return nil, fmt.Errorf("%s:%d: %w", name, index+firstLine, errElseInFragment)
		}

		if key, isTool := walk.read(line); isTool {
			found[key] = walk.place()
		}
	}

	return found, nil
}

// fragmentWalk is the fragment read up to a line: the marker lines opening
// the blocks around it, by depth from 1, and whether it is in [tools].
type fragmentWalk struct {
	depth   int
	opening map[int]string
	inTools bool
}

// read takes in the fragment's next line and is the tool it names, if any.
func (w *fragmentWalk) read(line string) (string, bool) {
	switch {
	case fragmentOpen.MatchString(line):
		w.depth++
		w.opening[w.depth] = line
	case fragmentEnd.MatchString(line):
		w.depth--
	case strings.HasPrefix(line, "[tools]"):
		w.inTools = true
	case strings.HasPrefix(line, toolTable):
		w.inTools = false

		return tableEnd.ReplaceAllString(strings.TrimPrefix(line, toolTable), ""), true
	case strings.HasPrefix(line, "["):
		w.inTools = false
	case w.inTools && toolLine.MatchString(line):
		before, _, _ := strings.Cut(line, "=")

		return strings.TrimRight(before, spaces), true
	default:
	}

	return "", false
}

// place is the condition of a tool named at the current line.
func (w *fragmentWalk) place() condition {
	around := []string{}
	for outer := outermost; outer <= w.depth; outer++ {
		around = append(around, w.opening[outer]+newline)
	}

	return condition{opening: strings.Join(around, ""), depth: w.depth}
}

// strip is the file without its `#` marker lines.
func strip(name string) (string, error) {
	text, err := os.ReadFile(name) //nolint:gosec // the caller names the file to read
	if err != nil {
		return "", fmt.Errorf("strip: %w", err)
	}

	kept := []string{}

	for _, line := range render.Lines(text) {
		if !stripped.MatchString(line) {
			kept = append(kept, line+newline)
		}
	}

	return strings.Join(kept, ""), nil
}
