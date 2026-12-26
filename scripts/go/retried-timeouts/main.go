// Retried-timeouts logs each GitHub Actions job that timed out and passed
// when rerun.
//
//	scripts/go.sh retried-timeouts [--since YYYY-MM-DD] [--max-retries N]
//	    [--log PATH] [REPO...]
//
// REPO is a name or owner/name the token's user owns; the default is every
// owned repository that is neither a fork nor archived. --since (default: 30
// days ago) bounds when a run was created, in UTC. --max-retries (default 2)
// bounds the failed executions before the pass. Each new job appends one
// JSON line to --log (default: local/retried_timeouts.jsonl under
// $CI_SHARED_DIR, which go.sh sets to this checkout), so a rerun over the
// same days adds nothing; the new rows and each repository's totals over the
// whole log print.
//
// The API reports a job that hit `timeout-minutes` as `cancelled`, as it does
// a job cancelled any other way, so a timeout is told by its annotation: "The
// job has exceeded the maximum execution time", or "The action ... has timed
// out after" for a step's limit. A job copied unchanged into a later attempt
// keeps its `started_at` and counts once. A row's outcome is how far the
// first timed-out execution's steps got as GitHub recorded them: `finished`
// (its `Complete job` ended, yet the job stayed open until the limit),
// `stopped` (some steps ended) or `no steps`. active_minutes runs to the last
// step recorded as done and recorded_minutes to the job's end. Exits 1 when a
// repository or run could not be read, after logging the rest; needs gh.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"ci-shared/scripts/go/internal/cli"
)

const (
	usage = "usage: retried-timeouts [--since YYYY-MM-DD] [--max-retries N] [--log PATH]" +
		" [REPO...]"
	// defaultRetries is the most failed executions before a pass that count.
	defaultRetries = 2
	// window is how far back a scan reads when --since is not given.
	window = 30 * 24 * time.Hour
	// afterName is where a program's own arguments start.
	afterName = 1
)

var (
	errSince   = errors.New("--since takes YYYY-MM-DD")
	errUnowned = errors.New("not an owned repository")
)

// options are what a call asks for.
type options struct {
	start      time.Time
	maxRetries int
	log        string
	names      []string
}

func main() {
	now := time.Now().UTC().Truncate(time.Second)
	os.Exit(scan(os.Args[afterName:], os.Getenv("CI_SHARED_DIR"), now,
		cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// scan logs what the call asks for and is the program's status.
func scan(args []string, root string, now time.Time, stdout, stderr *cli.Writer) int {
	call, err := parse(args, root, now)
	if err != nil {
		return cli.Refuse(err, usage, stdout, stderr)
	}

	status, err := record(&call, now, stdout, stderr)
	if err != nil {
		stderr.Print(err.Error())

		status = cli.StatusFailed
	}

	return cli.Finish(stdout, stderr, status)
}

func parse(args []string, root string, now time.Time) (options, error) {
	call := options{start: now, maxRetries: defaultRetries, log: "", names: nil}
	set := flag.NewFlagSet("retried-timeouts", flag.ContinueOnError)
	since := set.String("since", "", "YYYY-MM-DD (default: 30 days ago)")
	set.IntVar(&call.maxRetries, "max-retries", defaultRetries,
		"the most failed executions before the pass")
	set.StringVar(&call.log, "log", filepath.Join(root, "local", "retried_timeouts.jsonl"),
		"the log")

	names, err := cli.Parse(set, args)
	if err != nil {
		return call, err
	}

	call.names = names
	call.start, err = startOf(*since, now)

	return call, err
}

// startOf is the time --since names, its clock read as UTC, or 30 days
// before now when it names none.
func startOf(since string, now time.Time) (time.Time, error) {
	if since == "" {
		return now.Add(-window), nil
	}

	for _, layout := range []string{
		time.DateOnly, "2006-01-02T15:04", "2006-01-02T15:04:05", time.RFC3339,
	} {
		at, err := time.Parse(layout, since)
		if err == nil {
			return time.Date(at.Year(), at.Month(), at.Day(), at.Hour(), at.Minute(), at.Second(),
				none, time.UTC), nil
		}
	}

	return now, fmt.Errorf("%w, not %q", errSince, since)
}

// record scans the repositories, appends what is new to the log and prints
// it with the log's totals, and is the status of the scan; an error stops it.
func record(call *options, now time.Time, stdout, stderr *cli.Writer) (int, error) {
	repos, err := selectRepos(call.names)
	if err != nil {
		return cli.StatusFailed, err
	}

	logged, err := readLog(call.log)
	if err != nil {
		return cli.StatusFailed, err
	}

	seen := keys(logged)
	status := cli.StatusOK

	var added []entry

	for _, repo := range repos {
		fresh, read, err := scanFresh(repo, call, now, seen, stderr)
		if !read {
			status = cli.StatusFailed
		}

		if err != nil {
			return cli.StatusFailed, err
		}

		added = append(added, fresh...)
	}

	report(stdout, call.log, logged, added)

	return status, nil
}

// keys is what tells the entries apart.
func keys(entries []entry) map[entryKey]bool {
	seen := map[entryKey]bool{}
	for i := range entries {
		seen[entries[i].key()] = true
	}

	return seen
}

// scanFresh is the repository's entries the log lacks, appended to it, and
// whether all of the repository was read; an error is a log that could not
// be written.
func scanFresh(
	repo string, call *options, now time.Time, seen map[entryKey]bool, stderr *cli.Writer,
) ([]entry, bool, error) {
	found, read, err := scanRepo(repo, call, now, stderr)
	if err != nil {
		stderr.Print(err.Error())

		return nil, false, nil
	}

	fresh := slices.DeleteFunc(found, func(e entry) bool { return seen[e.key()] })
	slices.SortStableFunc(fresh, func(a, b entry) int {
		return strings.Compare(a.TimedOutAt, b.TimedOutAt)
	})

	return fresh, read, appendLog(call.log, fresh)
}

// report prints the new entries, the counts, and the totals of the whole log.
func report(stdout *cli.Writer, log string, logged, added []entry) {
	if len(added) > none {
		printNew(stdout, added)
	}

	stdout.Print(fmt.Sprintf("%d new, %d in %s", len(added), len(logged)+len(added), log))

	if len(logged)+len(added) > none {
		printTotals(stdout, slices.Concat(logged, added))
	}
}
