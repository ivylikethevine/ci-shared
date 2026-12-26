package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"ci-shared/scripts/go/internal/gh"
	"ci-shared/scripts/go/internal/repos"
)

const (
	// hidden is GitHub's answer to a token that may not read a setting, and
	// absent its answer for a repository without immutable releases.
	hidden = "HTTP 403"
	absent = "HTTP 404"
	// differing counts one ruleset or setting that differs, or could not be
	// read.
	differing = 1
	// ofRuleset ends what is said of one ruleset before its reason.
	ofRuleset = " ruleset: "
)

// listed is a ruleset as the repository's list names it.
type listed struct {
	ID   json.Number `json:"id"`
	Name string      `json:"name"`
}

// reading is one entry's comparison: its entry, the client with its token,
// and the tree's streams.
type reading struct {
	*tree

	target *repos.Covered
	client gh.Client
	name   string
}

// diffEntry compares the entry's rulesets and settings, and is how many
// differ or could not be read.
func (at *tree) diffEntry(target *repos.Covered) int {
	token, err := target.Token(at.fallback)
	if err != nil {
		at.stderr.Print(err.Error())

		return differing
	}

	read := &reading{
		tree: at, target: target, client: gh.Client{Token: token}, name: target.Name,
	}

	var live []listed

	err = read.client.Get(read.endpoint("rulesets?includes_parents=false"), &live)
	if err != nil {
		read.say("cannot list its rulesets: " + err.Error())

		return differing
	}

	differs := none
	for _, kind := range kinds(target) {
		differs += read.compare(kind, live)
	}

	return differs + read.pinning() + read.immutable()
}

// endpoint is the path under the entry's repository.
func (read *reading) endpoint(path string) string {
	return "repos/" + read.target.Repository + "/" + path
}

// say prints a line about the entry.
func (read *reading) say(line string) { read.stdout.Print(read.name + ": " + line) }

// liveID is the id of the first live ruleset with the title, or "".
func liveID(live []listed, title string) string {
	for _, each := range live {
		if each.Name == title {
			return each.ID.String()
		}
	}

	return ""
}

// compare diffs one ruleset with its live copy, and is 1 when they differ or
// the live one could not be read.
func (read *reading) compare(kind string, live []listed) int {
	rendered, err := render(read.root, &read.target.Entry, kind)

	var want map[string]any
	if err == nil {
		want, err = normalize(rendered)
	}

	if err != nil {
		read.say("cannot render its " + kind + ofRuleset + err.Error())

		return differing
	}

	title := "null"
	if name, isText := want["name"].(string); isText {
		title = name
	}

	found := liveID(live, title)
	if found == "" {
		read.say("no " + title + " ruleset")

		return differing
	}

	return read.against(kind, title, found, want)
}

// against diffs the rendered ruleset with the live one of that id.
func (read *reading) against(kind, title, found string, want map[string]any) int {
	var raw json.RawMessage

	err := read.client.Get(read.endpoint("rulesets/"+found), &raw)

	var got map[string]any
	if err == nil {
		got, err = normalize(raw)
	}

	if err != nil {
		read.say("cannot read its " + title + ofRuleset + err.Error())

		return differing
	}

	if _, has := got["bypass_actors"]; !has {
		read.stdout.Print(read.name + " " + kind +
			": bypass_actors hidden from this token; compared without them")
		delete(want, "bypass_actors")
	}

	label := read.name + " " + kind

	compared, err := unified(pretty(got), pretty(want), label+" (live)", label+" (shared)")
	if err != nil {
		read.say("cannot compare its " + title + ofRuleset + err.Error())

		return differing
	}

	if !compared.differs {
		return none
	}

	read.stdout.Print(strings.TrimSuffix(compared.text, "\n"))

	return differing
}

// pinning is 1 when actions need not be pinned to a full-length commit SHA,
// or that could not be read; a 403 is GitHub hiding it from the token.
func (read *reading) pinning() int {
	var permissions struct {
		ShaPinningRequired bool `json:"sha_pinning_required"`
	}

	err := read.client.Get(read.endpoint("actions/permissions"), &permissions)

	switch {
	case err == nil && !permissions.ShaPinningRequired:
		read.say("actions are not required to be pinned to a full-length commit SHA")

		return differing
	case err == nil:
		return none
	case strings.Contains(err.Error(), hidden):
		read.say("Actions settings hidden from this token; SHA pinning not compared")

		return none
	default:
		read.say("cannot read its Actions settings: " + err.Error())

		return differing
	}
}

// immutable is 1 when whether releases are immutable is not what the entry
// says, or could not be read; a 404 is a repository without them.
func (read *reading) immutable() int {
	var releases struct {
		Enabled bool `json:"enabled"`
	}

	want := read.target.ImmutableReleases
	err := read.client.Get(read.endpoint("immutable-releases"), &releases)

	switch {
	case err == nil, strings.Contains(err.Error(), absent):
	case strings.Contains(err.Error(), hidden):
		read.say("immutable releases hidden from this token; not compared")

		releases.Enabled = want
	default:
		read.say("cannot read whether its releases are immutable: " + err.Error())

		return differing
	}

	if releases.Enabled != want {
		read.say(fmt.Sprintf("immutable releases enabled is %t, but immutable_releases is %t",
			releases.Enabled, want))

		return differing
	}

	return none
}
