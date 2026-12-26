// Sync-remote opens or updates one pull request per repos/<name>.toml that
// brings the paths it lists in line with files/, templates rendered with the
// values it gives them.
//
//	SYNC_TOKEN_<NAME>=<token>... SYNC_SIGNING_KEY=<private key> \
//	SYNC_COMMITTER_NAME=<name> SYNC_COMMITTER_EMAIL=<email> \
//	  scripts/go.sh sync-remote [--dry-run | --drift] [NAME...]
//
// It works through the Git data API, so nothing is cloned: one commit on the
// base branch's head, on branch `ci-sync` (force-moved each run), and one
// pull request from it, opened as a draft and updated in place while open,
// turned back into a draft first if it was marked ready. A repository
// already in line gets nothing. NAME limits the run to those repositories;
// --dry-run reports what differs and writes nothing. --drift is a dry run
// that also fails each repository differing with no sync pull request open:
// one edited by hand, or whose pull request was closed unmerged. Each target
// is written with its own token, SYNC_TOKEN_<NAME> (else GH_TOKEN, for a
// local run), which needs Contents, Pull requests and Workflows read/write on
// that target alone. Before writing to a target, internal/protect checks its
// branches with that token, and a target that fails gets nothing. Exits with
// the number of repositories that failed or drifted. When
// GITHUB_STEP_SUMMARY is set (an Actions job), a Markdown section per target
// saying what it got, file by file, is appended to it.
//
// The targets require signed commits, so each commit is signed here with
// SYNC_SIGNING_KEY, an unencrypted OpenSSH private key registered as a
// signing key on the GitHub account whose verified email is
// SYNC_COMMITTER_EMAIL. A commit GitHub stores with other bytes than were
// signed, or does not verify, fails its target before the branch moves.
// $CI_SHARED_DIR is the tree holding repos/ and files/.
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/render"
	"ci-shared/scripts/go/internal/repos"
)

const (
	// afterName is where a program's own arguments start, and first a list's
	// first item.
	afterName = 1
	first     = 0
	// none is an empty count.
	none = 0
	// summaryMode is the job summary's permissions, should the run make it.
	summaryMode = 0o600
)

var errSummary = errors.New("the job summary")

// run is one call's settings and what it writes to.
type run struct {
	root, fallback string
	dry, drift     bool
	sourceSHA      string
	signer         *signer
	stdout, stderr *cli.Writer
	summary        *cli.Writer
	drifted        []string
}

func main() {
	os.Exit(sync(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), os.Getenv("GH_TOKEN"),
		cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// sync syncs the targets the arguments name and is the program's status: the
// number of targets that failed or drifted.
func sync(args []string, root, fallback string, stdout, stderr *cli.Writer) int {
	call := &run{
		root: root, fallback: fallback, dry: false, drift: false, sourceSHA: "", signer: nil,
		stdout: stdout, stderr: stderr, summary: cli.NewWriter(io.Discard), drifted: nil,
	}

	names := call.options(args)

	chosen, receipts, err := targetsOf(root, names)
	if err == nil {
		err = call.prepare()
	}

	if err != nil {
		stderr.Print(err.Error())

		return cli.Finish(stdout, stderr, cli.StatusFailed)
	}

	defer call.signer.close()

	failed := none

	for i, target := range chosen {
		if !call.syncTarget(target, receipts[i]) {
			failed++
		}
	}

	return cli.Finish(stdout, stderr, call.finish(failed))
}

// options takes the leading --dry-run or --drift, and is the names after.
func (call *run) options(args []string) []string {
	switch {
	case len(args) > none && args[first] == "--dry-run":
		call.dry = true
	case len(args) > none && args[first] == "--drift":
		call.dry, call.drift = true, true
	default:
		return args
	}

	return args[afterName:]
}

// targetsOf is the targets the names give and the paths each receives.
func targetsOf(root string, names []string) ([]*repos.Target, [][]render.Receipt, error) {
	targets, _, problems := repos.Read(root)
	if len(problems) > none {
		return nil, nil, errors.New(strings.Join(problems, "\n")) //nolint:err113 // the problems
	}

	chosen, err := repos.ChooseTargets(targets, names)
	if err != nil {
		return nil, nil, err
	}

	marked := render.NewMarked(root)
	receipts := make([][]render.Receipt, none, len(chosen))

	for _, target := range chosen {
		own, err := marked.Receipts(target)
		if err != nil {
			return nil, nil, err
		}

		receipts = append(receipts, own)
	}

	return chosen, receipts, nil
}

// prepare opens the job summary, writes its header, and, for a run that
// writes, readies the signing key.
func (call *run) prepare() error {
	if path := os.Getenv("GITHUB_STEP_SUMMARY"); path != "" {
		//nolint:gosec // the summary file Actions names
		file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, summaryMode)
		if err != nil {
			return fmt.Errorf("%w: %w", errSummary, err)
		}

		call.summary = cli.NewWriter(file)
	}

	call.sourceSHA = sourceSHA(call.root)
	reference := "`" + call.sourceSHA + "`"

	// a link where the workflow runs, a bare sha in a local run
	if repository := os.Getenv("GITHUB_REPOSITORY"); repository != "" {
		server := cmp.Or(os.Getenv("GITHUB_SERVER_URL"), "https://github.com")
		reference = fmt.Sprintf("[%s](%s/%s/commit/%s)", reference, server, repository,
			call.sourceSHA)
	}

	kind := ""

	switch {
	case call.drift:
		kind = " (drift check)"
	case call.dry:
		kind = " (dry run)"
	default:
	}

	call.say("## Sync"+kind, "", "Source commit "+reference+".", "")

	if call.dry {
		return nil
	}

	signing, err := newSigner()
	call.signer = signing

	return err
}

// sourceSHA is the commit the run syncs from: SOURCE_SHA, else the tree's
// head, else "unknown".
func sourceSHA(root string) string {
	//nolint:gosec // git's own arguments: no shell reads the tree's path
	out, err := exec.CommandContext(context.Background(), "git", "-C", root, "rev-parse", "HEAD").
		Output()

	head := strings.TrimSpace(string(out))
	if err != nil {
		head = ""
	}

	return cmp.Or(os.Getenv("SOURCE_SHA"), head, "unknown")
}

// say appends the lines to the job summary.
func (call *run) say(lines ...string) {
	for _, line := range lines {
		call.summary.Print(line)
	}
}

// finish reports the drifted targets, and is the run's status.
func (call *run) finish(failed int) int {
	if len(call.drifted) > none {
		call.stdout.Print("::error title=drift::" + strings.Join(call.drifted, " ") +
			": differs from files/ with no sync pull request open")
	}

	if call.summary.Err != nil {
		call.stderr.Print(fmt.Sprintf("%v: %v", errSummary, call.summary.Err))

		failed++
	}

	return failed + len(call.drifted)
}

// syncTarget checks the target's branch protection with its own token, then
// syncs it; a target that fails stops only its own writes. It is whether it
// went through.
func (call *run) syncTarget(target *repos.Target, receipts []render.Receipt) bool {
	err := call.syncWith(target, receipts)
	if err == nil {
		return true
	}

	call.stderr.Print(err.Error())
	call.stdout.Print("::error title=sync " + target.Name + "::sync failed, see the lines above")
	// a target writes its section last, so a failed one has none yet
	call.say("### "+target.Name, "", "Failed; nothing written. See the log.", "")

	return false
}

func (call *run) syncWith(target *repos.Target, receipts []render.Receipt) error {
	token, err := target.Token(call.fallback)
	if err != nil {
		return err
	}

	targeted := newTargetRun(call, target, token)

	if !call.dry && !targeted.protected() {
		return fmt.Errorf("%s: %w", target.Name, errUnprotected)
	}

	return targeted.sync(receipts)
}
