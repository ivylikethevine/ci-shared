package main

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// textBreaks end a line of text, as Python's str.splitlines reads it
	// (NEL, LINE SEPARATOR and PARAGRAPH SEPARATOR spelled in UTF-8), and
	// byteBreaks a line of bytes, as bytes.splitlines does; "\r\n" ends one
	// line in both.
	textBreaks = "\n\r\v\f\x1c\x1d\x1e\xc2\x85\xe2\x80\xa8\xe2\x80\xa9"
	byteBreaks = "\n\r"
	// matched counts both sides of a match, for a ratio.
	matched = 2.0
	// none is an empty count, and one a count of one.
	none = 0
	one  = 1
)

// splitLines is the text's lines, without their breaks; a last line without
// one is still a line.
func splitLines(text, breaks string) []string {
	var lines []string

	start := none

	for place := none; place < len(text); {
		char, size := utf8.DecodeRuneInString(text[place:])
		place += size

		if !strings.ContainsRune(breaks, char) {
			continue
		}

		lines = append(lines, text[start:place-size])
		if char == '\r' && strings.HasPrefix(text[place:], "\n") {
			place++
		}

		start = place
	}

	if start < len(text) {
		lines = append(lines, text[start:])
	}

	return lines
}

// block is a run of size equal lines, at a in the one list and b in the other.
type block struct {
	a, b, size int
}

// matcher finds the matching blocks of two lists of lines as Python's
// difflib.SequenceMatcher does with no junk and autojunk off, so its counts
// and ratios are difflib's.
type matcher struct {
	a, b []string
	// where is each line of b's places in b, in order.
	where map[string][]int
}

func newMatcher(before, after []string) *matcher {
	where := map[string][]int{}
	for place, line := range after {
		where[line] = append(where[line], place)
	}

	return &matcher{a: before, b: after, where: where}
}

// longest is the longest block within the span, the earliest in a, then in
// b, of those as long. With no junk, a block the search finds cannot grow at
// either end, so difflib's extension passes change nothing and are left out.
func (m *matcher) longest(searched span) block {
	best := block{a: searched.aFrom, b: searched.bFrom, size: none}
	runs := map[int]int{}

	for line := searched.aFrom; line < searched.aTo; line++ {
		places := m.where[m.a[line]]
		next := map[int]int{}
		from := sort.SearchInts(places, searched.bFrom)
		to := sort.SearchInts(places, searched.bTo)

		for _, place := range places[from:to] {
			size := runs[place-one] + one
			next[place] = size

			if size > best.size {
				best = block{a: line - size + one, b: place - size + one, size: size}
			}
		}

		runs = next
	}

	return best
}

// span is a[aFrom:aTo] and b[bFrom:bTo], still to search.
type span struct {
	aFrom, aTo, bFrom, bTo int
}

// sides is what is left of the span to search on each side of its match:
// nothing when it has none, and no side with nothing in a or in b.
func sides(searched span, match block) []span {
	var left []span

	aEnd, bEnd := match.a+match.size, match.b+match.size

	if match.size > none && searched.aFrom < match.a && searched.bFrom < match.b {
		left = append(left,
			span{aFrom: searched.aFrom, aTo: match.a, bFrom: searched.bFrom, bTo: match.b})
	}

	if match.size > none && aEnd < searched.aTo && bEnd < searched.bTo {
		left = append(left, span{aFrom: aEnd, aTo: searched.aTo, bFrom: bEnd, bTo: searched.bTo})
	}

	return left
}

// blocks is the matching blocks in order, as difflib's queue of spans finds
// them: the longest, then the longest on each side of it.
func (m *matcher) blocks() []block {
	queue := []span{{aFrom: none, aTo: len(m.a), bFrom: none, bTo: len(m.b)}}

	var found []block

	for len(queue) > none {
		last := len(queue) - one
		searched := queue[last]

		match := m.longest(searched)
		queue = append(queue[:last], sides(searched, match)...)

		if match.size > none {
			found = append(found, match)
		}
	}

	slices.SortFunc(found, func(x, y block) int {
		return cmp.Or(cmp.Compare(x.a, y.a), cmp.Compare(x.b, y.b))
	})

	return found
}

// difference is how the other copy differs from the reference, for its line
// of the report: the lines difflib's opcodes change, each change counted at
// its longer side, and the ratio of matched lines.
func difference(reference, other []byte) string {
	if !utf8.Valid(reference) || !utf8.Valid(other) {
		return "binary"
	}

	before := splitLines(string(reference), textBreaks)
	after := splitLines(string(other), textBreaks)
	found := newMatcher(before, after).blocks()

	changed, matches := none, none
	inBefore, inAfter := none, none

	// each gap before a block, and the one after the last, is one change
	for _, match := range append(found, block{a: len(before), b: len(after), size: none}) {
		changed += max(match.a-inBefore, match.b-inAfter)
		matches += match.size
		inBefore, inAfter = match.a+match.size, match.b+match.size
	}

	// two copies in different groups differ, so they hold a line between them
	ratio := matched * float64(matches) / float64(len(before)+len(after))

	return fmt.Sprintf("%d lines differ of %d, ratio %.2f", changed, len(after), ratio)
}
