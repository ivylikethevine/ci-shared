package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"

	"ci-shared/scripts/go/internal/repos"
)

// rows is a row per path each target, or each of the names alone, receives.
func rows(root string, names []string) (string, error) {
	targets, _, problems := repos.Read(root)
	if len(problems) > none {
		return "", fail(statusFailed, problems...)
	}

	chosen, err := choose(targets, names)
	if err != nil {
		return "", err
	}

	marked := markedPaths{root: root, read: map[string]bool{}}
	found := []string{}

	for _, target := range chosen {
		own, err := marked.rowsOf(target)
		if err != nil {
			return "", err
		}

		found = append(found, own...)
	}

	return strings.Join(found, ""), nil
}

// choose are the targets the names name, or every target for none; a name
// that is no target fails, naming it.
func choose(targets []repos.Target, names []string) ([]*repos.Target, error) {
	chosen, known := []*repos.Target{}, make([]string, none, len(targets))

	for index := range targets {
		known = append(known, targets[index].Name)
		if len(names) == none || slices.Contains(names, targets[index].Name) {
			chosen = append(chosen, &targets[index])
		}
	}

	unknown := slices.DeleteFunc(slices.Clone(names), func(name string) bool {
		return slices.Contains(known, name)
	})
	if len(unknown) > none {
		return nil, fail(statusFailed, "repos/ has no target "+strings.Join(unknown, ", "))
	}

	return chosen, nil
}

// markedPaths are the paths of files/ read for markers, each once, however
// many targets receive it, and whether each is a template.
type markedPaths struct {
	root string
	read map[string]bool
}

// rowsOf are the target's rows, a path each.
func (m markedPaths) rowsOf(target *repos.Target) ([]string, error) {
	found := make([]string, none, len(target.Files))

	for _, path := range target.Files {
		row, err := m.row(target, path)
		if err != nil {
			return nil, err
		}

		found = append(found, row)
	}

	return found, nil
}

// row is the target's row for the path: its name and the path, then the
// pairs its template takes.
func (m markedPaths) row(target *repos.Target, path string) (string, error) {
	own, row := pairs(target.Templates[path]), []string{target.Name, path}

	if _, done := m.read[path]; len(own) == none && !done {
		data, err := os.ReadFile(shared(m.root, path))
		if err != nil {
			return "", fmt.Errorf("rows: %w", err)
		}

		m.read[path] = isTemplate(data)
	}

	if len(own) > none || m.read[path] {
		row = append(row, repoKey+"="+target.Name)
		row = append(append(row, pairs(target.Values)...), own...)
	}

	return strings.Join(row, space) + newline, nil
}

// pairs are the values as KEY=VALUE words, sorted, each space spelled %20.
func pairs(values map[string]string) []string {
	words := make([]string, none, len(values))
	for _, key := range slices.Sorted(maps.Keys(values)) {
		words = append(words, key+"="+strings.ReplaceAll(values[key], space, encodedSpace))
	}

	return words
}
