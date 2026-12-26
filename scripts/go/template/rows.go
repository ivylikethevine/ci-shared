package main

import (
	"maps"
	"slices"
	"strings"

	"ci-shared/scripts/go/internal/render"
	"ci-shared/scripts/go/internal/repos"
)

// rows is a row per path each target, or each of the names alone, receives.
func rows(root string, names []string) (string, error) {
	targets, _, problems := repos.Read(root)
	if len(problems) > none {
		return "", fail(statusFailed, problems...)
	}

	chosen, err := repos.ChooseTargets(targets, names)
	if err != nil {
		return "", fail(statusFailed, err.Error())
	}

	marked := render.NewMarked(root)
	found := []string{}

	for _, target := range chosen {
		receipts, err := marked.Receipts(target)
		if err != nil {
			return "", err
		}

		for i := range receipts {
			found = append(found, row(target, &receipts[i]))
		}
	}

	return strings.Join(found, ""), nil
}

// row is the target's row for the path: its name and the path, then the
// pairs its template takes.
func row(target *repos.Target, receipt *render.Receipt) string {
	words := []string{target.Name, receipt.Path}

	if receipt.Template {
		words = append(words, render.RepoKey+"="+target.Name)
		words = append(append(words, pairs(target.Values)...), pairs(receipt.Own)...)
	}

	return strings.Join(words, space) + newline
}

// pairs are the values as KEY=VALUE words, sorted, each space spelled %20.
func pairs(values map[string]string) []string {
	words := make([]string, none, len(values))
	for _, key := range slices.Sorted(maps.Keys(values)) {
		words = append(words, key+"="+strings.ReplaceAll(values[key], space, encodedSpace))
	}

	return words
}
