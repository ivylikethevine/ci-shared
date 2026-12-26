// Protection fails unless each repos/<name>.toml repository has a `main` and
// a `dev` that its sync token cannot change except through a pull request:
// both block force pushes and deletion, `main` requires a pull request, and
// `dev` requires a pull request or signed commits (the token's commits are
// unsigned, so it reaches `dev` only through a pull request GitHub merges). A
// rule counts only from an active ruleset the token's own actor (the sync
// App, in sync.yml) cannot bypass outside a pull request. rulesets/ holds the
// shared rulesets that pass. This repository's `main` (rulesets/self.toml) is
// held to the same, its `dev` to nothing: a push to its main reaches every
// target.
//
//	SYNC_TOKEN_<NAME>=<token>... scripts/go.sh protection [NAME...]
//	GH_TOKEN=<token> scripts/go.sh protection [NAME...]
//
// Each target is read with its own SYNC_TOKEN_<NAME>, else with GH_TOKEN;
// NAME limits the check to those targets. Fails closed: a missing token, an
// invalid repos/ config, an API error, a response of the wrong shape or a
// bypass level it does not know each fail the branch. Prints one line per
// branch and exits 1 if any fails. Each token needs Metadata read on its
// target, and must be the one the sync writes with: the bypass is read for
// its actor. $CI_SHARED_DIR is the tree holding repos/ and rulesets/.
package main

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/gh"
	"ci-shared/scripts/go/internal/repos"
)

const (
	// afterName is where a program's own arguments start, and none an empty
	// count.
	afterName = 1
	none      = 0
	// the branches checked.
	branchMain = "main"
	branchDev  = "dev"
	// annotation starts a failure's line, which Actions shows as an error.
	annotation = "::error title=protection "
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

func main() {
	os.Exit(run(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), os.Getenv("GH_TOKEN"),
		cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// run checks the repositories the names give, or all of them, and is the
// program's status.
func run(names []string, root, fallback string, stdout, stderr *cli.Writer) int {
	targets, self, problems := repos.Read(root)
	for _, problem := range problems {
		stderr.Print(problem)
	}

	if len(problems) > none {
		return cli.Finish(stdout, stderr, cli.StatusFailed)
	}

	chosen, err := repos.Choose(repos.CoveredOf(targets, self), names)
	if err != nil {
		stderr.Print(err.Error())

		return cli.Finish(stdout, stderr, cli.StatusFailed)
	}

	status := cli.StatusOK

	for i := range chosen {
		if !checkRepository(&chosen[i], fallback, stdout) {
			status = cli.StatusFailed
		}
	}

	return cli.Finish(stdout, stderr, status)
}

// checkRepository prints a line per branch of the repository, and is whether
// every one is protected.
func checkRepository(target *repos.Covered, fallback string, stdout *cli.Writer) bool {
	token, err := target.Token(fallback)
	if err != nil {
		stdout.Print(annotation + target.Repository + "::" + err.Error())

		return false
	}

	branches := []string{branchMain, branchDev}
	if target.Self {
		branches = []string{branchMain}
	}

	protected := true

	for _, branch := range branches {
		reason := checkBranch(gh.Client{Token: token}, target.Repository, branch)
		if reason == "" {
			stdout.Print(target.Repository + space + branch + ": protected")

			continue
		}

		stdout.Print(annotation + target.Repository + space + branch + "::" + reason)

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
