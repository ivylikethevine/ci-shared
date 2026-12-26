// Rulesets renders the shared rulesets for a target, or compares them with
// the ones live on GitHub. rulesets/main.json, dev.json and stable.json (the
// v* and *-rc tags) hold what every target shares; the [rulesets.main] table
// of repos/<name>.toml holds the values that are its own on main: the
// required status checks, the code scanning tools, the coverage floor and
// whether code quality is gated. rulesets/self.toml gives this repository's
// own, for its main alone.
//
//	scripts/go.sh rulesets render NAME main|dev|stable
//	SYNC_TOKEN_<NAME>=<token>... scripts/go.sh rulesets diff [NAME...]
//	GH_TOKEN=<token> scripts/go.sh rulesets diff [NAME...]
//
// render prints JSON that GitHub's ruleset import takes (Settings → Rules →
// Rulesets → New ruleset → Import a ruleset). diff prints a unified diff per
// ruleset that differs, then two settings beside them: actions pinned to a
// full-length commit SHA (every repository) and immutable releases (where
// immutable_releases is true). It reads only, and exits with the number that
// differ or could not be read. Each repository is read with its own
// SYNC_TOKEN_<NAME>, else with GH_TOKEN. GitHub returns a ruleset's
// bypass_actors, and either setting, only to a token with Administration
// read, so what is hidden is left out of the comparison, and named.
// $CI_SHARED_DIR is the tree holding repos/ and rulesets/.
package main

import (
	"errors"
	"os"
	"strings"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/repos"
)

const (
	usage       = "usage: rulesets render NAME main|dev|stable | diff [NAME...]"
	renderUsage = "usage: rulesets render NAME main|dev|stable"
	// afterName is where a program's own arguments, or a command's, start;
	// first is a list's first item.
	afterName = 1
	first     = 0
	// renderArguments are render's own: the command, NAME and the kind.
	renderArguments = 3
	nameArgument    = 1
	kindArgument    = 2
	// none is an empty count.
	none = 0
)

// tree is the tree's entries, the token the program started with, and the
// streams it prints to.
type tree struct {
	root           string
	entries        []repos.Covered
	fallback       string
	stdout, stderr *cli.Writer
}

func main() {
	os.Exit(run(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), os.Getenv("GH_TOKEN"),
		cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// run carries out the call and is the program's status.
func run(args []string, root, fallback string, stdout, stderr *cli.Writer) int {
	targets, self, problems := repos.Read(root)
	for _, problem := range problems {
		stderr.Print(problem)
	}

	if len(problems) > none {
		return cli.Finish(stdout, stderr, cli.StatusFailed)
	}

	loaded := &tree{
		root: root, entries: repos.CoveredOf(targets, self), fallback: fallback,
		stdout: stdout, stderr: stderr,
	}

	return cli.Finish(stdout, stderr, loaded.dispatch(args))
}

// kinds are the rulesets the entry has: a target's three, this repository's
// main alone.
func kinds(entry *repos.Covered) []string {
	if entry.Self {
		return []string{kindMain}
	}

	return []string{kindMain, kindDev, kindStable}
}

// dispatch carries out the command the arguments name, and is its status.
func (at *tree) dispatch(args []string) int {
	switch {
	case len(args) == renderArguments && args[first] == "render":
		return at.renderCommand(args[nameArgument], args[kindArgument])
	case len(args) > none && args[first] == "render":
		at.stderr.Print(renderUsage)

		return cli.StatusUsage
	case len(args) > none && args[first] == "diff":
		return at.diffCommand(args[afterName:])
	default:
		at.stderr.Print(usage)

		return cli.StatusUsage
	}
}

func (at *tree) renderCommand(name, kind string) int {
	var entry *repos.Entry
	if found := repos.Named(at.entries, name); found != nil {
		entry = &found.Entry
	}

	data, err := render(at.root, entry, kind)

	switch {
	case errors.Is(err, errUnknownKind):
		at.stderr.Print(err.Error())

		return cli.StatusUsage
	case errors.Is(err, repos.ErrNoTarget):
		at.stderr.Print(err.Error() + " " + name)

		return cli.StatusFailed
	case err != nil:
		at.stderr.Print(err.Error())

		return cli.StatusFailed
	default:
		at.stdout.Print(strings.TrimSuffix(string(data), "\n"))

		return cli.StatusOK
	}
}

// diffCommand compares the chosen entries' rulesets, and is how many differ
// or could not be read.
func (at *tree) diffCommand(names []string) int {
	chosen, err := repos.Choose(at.entries, names)
	if err != nil {
		at.stderr.Print(err.Error())

		return cli.StatusFailed
	}

	differs := none

	for i := range chosen {
		differs += at.diffEntry(&chosen[i])
	}

	return differs
}
