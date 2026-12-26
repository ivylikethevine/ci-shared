// Package protect checks that a repository's `main` and `dev` cannot be
// changed by its sync token except through a pull request: both block force
// pushes and deletion, `main` requires a pull request, and `dev` requires a
// pull request or signed commits (the token's commits are unsigned, so it
// reaches `dev` only through a pull request GitHub merges). A rule counts
// only from an active ruleset the token's own actor cannot bypass outside a
// pull request. This repository's `main` is held to the same, its `dev` to
// nothing. It fails closed: an API error, a response of the wrong shape or a
// bypass level it does not know each fail the branch.
package protect

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/gh"
	"ci-shared/scripts/go/internal/repos"
)

const (
	// Annotation starts a failure's line, which Actions shows as an error.
	Annotation = "::error title=protection "
	// none is an empty count.
	none = 0
	// the branches checked.
	branchMain = "main"
	branchDev  = "dev"
	space      = " "
)

// requirements are the rules a branch needs, each a list of rules any one of
// which will do.
func requirements(branch string) [][]string {
	if branch == branchMain {
		return [][]string{{"non_fast_forward"}, {"deletion"}, {"pull_request"}}
	}

	return [][]string{{"non_fast_forward"}, {"deletion"}, {"pull_request", "required_signatures"}}
}

// counts is whether a ruleset's rules count: it is the one asked for, it is
// active, and the token's actor cannot bypass it outside a pull request. A
// bypass level missing from the response, or one GitHub adds later, does not
// count.
func counts(set *ruleset, id int64) bool {
	return set.ID == id && set.Enforcement == "active" &&
		slices.Contains([]string{"never", "pull_requests_only"}, set.CurrentUserCanBypass)
}

type ref struct {
	Ref string `json:"ref"`
}

// branchRule is a rule GitHub applies to the branch, and its ruleset.
type branchRule struct {
	Type      string `json:"type"`
	RulesetID *int64 `json:"ruleset_id"`
}

type ruleset struct {
	ID                   int64  `json:"id"`
	Name                 string `json:"name"`
	Enforcement          string `json:"enforcement"`
	CurrentUserCanBypass string `json:"current_user_can_bypass"`
}

// Check prints a line per branch of the repository, read with the token,
// and is whether every one is protected.
func Check(target *repos.Covered, token string, out *cli.Writer) bool {
	branches := []string{branchMain, branchDev}
	if target.Self {
		branches = []string{branchMain}
	}

	protected := true

	for _, branch := range branches {
		reason := checkBranch(gh.Client{Token: token}, target.Repository, branch)
		if reason == "" {
			out.Print(target.Repository + space + branch + ": protected")

			continue
		}

		out.Print(Annotation + target.Repository + space + branch + "::" + reason)

		protected = false
	}

	return protected
}

// checkBranch is why the branch fails, or "" when it is protected.
func checkBranch(client gh.Client, slug, branch string) string {
	endpoint := func(path string) string { return "repos/" + slug + "/" + path }

	var raw json.RawMessage

	err := client.Get(endpoint("git/matching-refs/heads/"+branch), &raw)
	if err != nil {
		return "cannot list its refs: " + err.Error()
	}

	// matching-refs matches by prefix, so the exact ref is picked out
	var refs []ref

	exact := func(each ref) bool { return each.Ref == "refs/heads/"+branch }
	if json.Unmarshal(raw, &refs) != nil || !slices.ContainsFunc(refs, exact) {
		return "no such branch"
	}

	err = client.Get(endpoint("rules/branches/"+branch+"?per_page=100"), &raw)
	if err != nil {
		return "cannot read its rules: " + err.Error()
	}

	var rules []branchRule

	err = json.Unmarshal(raw, &rules)
	if err != nil {
		return "unexpected rules response: " + err.Error()
	}

	return weigh(client, endpoint, branch, rules)
}

// weigh is what the branch lacks, given its rules, or "" when it lacks
// nothing: each ruleset is read, and its rules count only where it does.
func weigh(
	client gh.Client, endpoint func(string) string, branch string, rules []branchRule,
) string {
	var held, bypassed []string

	for _, rulesetID := range rulesetIDs(rules) {
		var set ruleset

		err := client.Get(endpoint(fmt.Sprintf("rulesets/%d", rulesetID)), &set)
		if err != nil {
			return fmt.Sprintf("cannot read ruleset %d: %v", rulesetID, err)
		}

		if !counts(&set, rulesetID) {
			bypassed = append(bypassed, fmt.Sprintf("%s (%s, bypass %s)", set.Name,
				set.Enforcement, cmp.Or(set.CurrentUserCanBypass, "null")))

			continue
		}

		held = append(held, typesOf(rules, rulesetID)...)
	}

	return lacking(branch, held, bypassed)
}

// rulesetIDs is the rulesets the rules come from, each once, in order.
func rulesetIDs(rules []branchRule) []int64 {
	var ids []int64

	for _, each := range rules {
		if each.RulesetID != nil {
			ids = append(ids, *each.RulesetID)
		}
	}

	return slices.Compact(slices.Sorted(slices.Values(ids)))
}

// typesOf is the types of the rules that ruleset gives.
func typesOf(rules []branchRule, rulesetID int64) []string {
	var types []string

	for _, each := range rules {
		if each.RulesetID != nil && *each.RulesetID == rulesetID {
			types = append(types, each.Type)
		}
	}

	return types
}

// lacking is what the branch lacks among the rules held, and the rulesets
// that did not count, or "".
func lacking(branch string, held, bypassed []string) string {
	var missing []string

	isHeld := func(name string) bool { return slices.Contains(held, name) }

	for _, needed := range requirements(branch) {
		if !slices.ContainsFunc(needed, isHeld) {
			missing = append(missing, strings.Join(needed, " or "))
		}
	}

	if len(missing) == none {
		return ""
	}

	reason := "lacks " + strings.Join(missing, ", ")
	if len(bypassed) > none {
		reason += "; not counted: " + strings.Join(bypassed, space)
	}

	return reason
}
