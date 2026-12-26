package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const (
	// the ranks jq sorts values by, coarsened: what is neither a number nor
	// a string (null, a boolean) first.
	otherRank  = 0
	numberRank = 1
	stringRank = 2
	// fileMode is a compared copy's permissions.
	fileMode = 0o600
)

// githubKeys are what GitHub adds to a ruleset it returns.
func githubKeys() []string {
	return []string{
		"id", "node_id", "source", "source_type", "_links", "created_at", "updated_at",
		"current_user_can_bypass",
	}
}

// sortKey is a value as jq orders it: by rank, then as a number or a string.
type sortKey struct {
	rank   int
	number *big.Float
	text   string
}

func keyOf(value any) sortKey {
	switch typed := value.(type) {
	case json.Number:
		number, _ := new(big.Float).SetString(typed.String())

		return sortKey{rank: numberRank, number: number, text: ""}
	case string:
		return sortKey{rank: stringRank, number: new(big.Float), text: typed}
	default:
		return sortKey{rank: otherRank, number: new(big.Float), text: ""}
	}
}

func compareKeys(left, right sortKey) int {
	return cmp.Or(cmp.Compare(left.rank, right.rank), left.number.Cmp(right.number),
		strings.Compare(left.text, right.text))
}

func asTable(value any) map[string]any {
	switch typed := value.(type) {
	case map[string]any:
		return typed
	default:
		return nil
	}
}

func asList(value any) []any {
	switch typed := value.(type) {
	case []any:
		return typed
	default:
		return nil
	}
}

// sortBy sorts the list in place as jq's sort_by does by those fields of
// each item, or as its sort does by each item itself.
func sortBy(list []any, fields ...string) {
	keys := func(item any) []sortKey {
		if len(fields) == none {
			return []sortKey{keyOf(item)}
		}

		found := make([]sortKey, none, len(fields))
		for _, field := range fields {
			found = append(found, keyOf(asTable(item)[field]))
		}

		return found
	}

	slices.SortStableFunc(list, func(left, right any) int {
		return slices.CompareFunc(keys(left), keys(right), compareKeys)
	})
}

// normalize is the ruleset without what GitHub adds and with its lists in
// one order, so a rendered ruleset and a live one compare equal when they
// hold the same rules; its keys print sorted.
func normalize(data []byte) (map[string]any, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	var doc map[string]any

	err := decoder.Decode(&doc)
	if err != nil {
		return nil, fmt.Errorf("not a ruleset: %w", err)
	}

	for _, key := range githubKeys() {
		delete(doc, key)
	}

	sortBy(asList(doc["bypass_actors"]), "actor_type", "actor_id")

	for _, list := range asTable(asTable(doc["conditions"])["ref_name"]) {
		sortBy(asList(list))
	}

	rules := asList(doc["rules"])
	sortBy(rules, "type")

	for _, item := range rules {
		parameters := asTable(asTable(item)["parameters"])
		sortBy(asList(parameters[statusChecks]), "context")
		sortBy(asList(parameters["code_scanning_tools"]), "tool")
		sortBy(asList(parameters["allowed_merge_methods"]))
	}

	return doc, nil
}

// comparison is `diff -u`'s output for two texts, and whether they differ.
type comparison struct {
	text    string
	differs bool
}

// unified compares the two texts under their labels; a copy that could not
// be written, or a diff that did not run, counts as differing. An error is a
// folder for the copies that could not be made or removed.
func unified(live, shared, liveLabel, sharedLabel string) (comparison, error) {
	dir, err := os.MkdirTemp("", "rulesets.")
	if err != nil {
		return comparison{text: "", differs: false}, fmt.Errorf("copies: %w", err)
	}

	livePath, sharedPath := filepath.Join(dir, "live"), filepath.Join(dir, "shared")
	written := errors.Join(os.WriteFile(livePath, []byte(live), fileMode),
		os.WriteFile(sharedPath, []byte(shared), fileMode))

	//nolint:gosec // diff's own arguments: no shell reads them
	out, ran := exec.CommandContext(context.Background(), "diff", "-u", "--label", liveLabel,
		"--label", sharedLabel, livePath, sharedPath).CombinedOutput()

	return comparison{text: string(out), differs: errors.Join(written, ran) != nil},
		errors.Join(os.RemoveAll(dir))
}
