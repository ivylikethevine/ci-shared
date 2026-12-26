// Job-durations measures how long each job takes when it passes, to size
// `timeout-minutes`.
//
//	scripts/go.sh job-durations [--runs N] OWNER/NAME...
//
// It reads each active workflow's newest N successful runs (default 20), the
// latest attempt of each, and prints one tab-separated row per repository,
// workflow file and job name: passing executions, median minutes, longest
// minutes, and the limit that longest suggests, 1.5 times it rounded up to a
// multiple of 5. Rows from a job seen fewer than 5 times suggest nothing.
// Redirect the output under local/. Exits 1 when a repository or workflow
// could not be read, after printing the rest; needs gh.
package main

import (
	"errors"
	"flag"
	"fmt"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"time"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/gh"
)

const (
	usage = "usage: job-durations [--runs N] OWNER/NAME..."
	// defaultRuns is how many passing runs of a workflow are read.
	defaultRuns = 20
	// minSamples is the fewest executions a limit is suggested from.
	minSamples = 5
	// margin is the share of the longest execution a limit takes, and step
	// what the limit is a multiple of, in minutes.
	margin = 1.5
	step   = 5
	// afterName is where a program's own arguments start.
	afterName = 1
	// none is the length of an empty list, and of no time.
	none = 0
	// halves splits a count in two, for a median, and odd is the rest of an
	// odd count's halving; previous is the item before one.
	halves   = 2
	odd      = 1
	previous = 1
)

// errNoRepos is a call that names no repository.
var errNoRepos = errors.New("no OWNER/NAME given")

type workflow struct {
	ID    int64  `json:"id"`
	Path  string `json:"path"`
	State string `json:"state"`
}

type run struct {
	ID int64 `json:"id"`
}

type job struct {
	Name        string    `json:"name"`
	Conclusion  string    `json:"conclusion"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at"`
}

func main() {
	os.Exit(scan(os.Args[afterName:], cli.NewWriter(os.Stdout), cli.NewWriter(os.Stderr)))
}

// scan prints the rows of the repositories the arguments name, and is the
// program's status.
func scan(args []string, stdout, stderr *cli.Writer) int {
	set := flag.NewFlagSet("job-durations", flag.ContinueOnError)
	runs := set.Int("runs", defaultRuns, "passing runs read per workflow")

	repos, err := cli.Parse(set, args)
	if err == nil && len(repos) == none {
		err = errNoRepos
	}

	if err != nil {
		return cli.Refuse(err, usage, stdout, stderr)
	}

	status := cli.StatusOK

	for _, repo := range repos {
		if !scanRepo(repo, *runs, stdout, stderr) {
			status = cli.StatusFailed
		}
	}

	return cli.Finish(stdout, stderr, status)
}

// scanRepo prints the repository's rows and each workflow it could not read,
// and is whether it read them all.
func scanRepo(repo string, runs int, stdout, stderr *cli.Writer) bool {
	var listing struct {
		Workflows []workflow `json:"workflows"`
	}

	err := gh.Get(fmt.Sprintf("repos/%s/actions/workflows?per_page=%d", repo, gh.PerPage), &listing)
	if err != nil {
		stderr.Print(err.Error())

		return false
	}

	inactive := func(flow workflow) bool { return flow.State != "active" }
	read := true

	for _, flow := range slices.DeleteFunc(listing.Workflows, inactive) {
		rows, err := scanWorkflow(repo, flow, runs)
		if err != nil {
			stderr.Print(err.Error())

			read = false
		}

		for _, row := range rows {
			stdout.Print(row)
		}
	}

	return read
}

// scanWorkflow is the workflow's rows, one per job name.
func scanWorkflow(repo string, flow workflow, runs int) ([]string, error) {
	var listing struct {
		WorkflowRuns []run `json:"workflow_runs"`
	}

	endpoint := fmt.Sprintf("repos/%s/actions/workflows/%d/runs?status=success&per_page=%d",
		repo, flow.ID, runs)

	err := gh.Get(endpoint, &listing)
	if err != nil {
		return nil, err
	}

	samples := map[string][]float64{}

	for _, passed := range listing.WorkflowRuns {
		err = addSamples(samples, fmt.Sprintf("repos/%s/actions/runs/%d/jobs", repo, passed.ID))
		if err != nil {
			return nil, err
		}
	}

	rows := make([]string, none, len(samples))
	for _, name := range slices.Sorted(maps.Keys(samples)) {
		rows = append(rows, row(repo, flow.Path, name, samples[name]))
	}

	return rows, nil
}

// addSamples adds the minutes of each job of the listing at path that passed
// to its name's.
func addSamples(samples map[string][]float64, path string) error {
	jobs, err := gh.Pages[job](path, "jobs", "")

	for i := range jobs {
		if jobs[i].Conclusion == "success" {
			samples[jobs[i].Name] = append(samples[jobs[i].Name], minutes(&jobs[i]))
		}
	}

	return err
}

// minutes is how long the job ran, none when it ended before its start.
func minutes(done *job) float64 {
	end := done.CompletedAt
	if end.IsZero() {
		end = done.StartedAt
	}

	return max(end.Sub(done.StartedAt).Minutes(), none)
}

// row is a job's line of the output, from its executions' minutes.
func row(repo, path, name string, samples []float64) string {
	sorted := slices.Sorted(slices.Values(samples))
	longest := sorted[len(sorted)-previous]

	suggestion := "-"
	if len(sorted) >= minSamples {
		suggestion = strconv.Itoa(step * int(math.Ceil(longest*margin/step)))
	}

	return fmt.Sprintf("%s\t%s\t%s\t%d\t%.1f\t%.1f\t%s",
		repo, path, name, len(sorted), median(sorted), longest, suggestion)
}

// median is the middle of the sorted values, or the mean of the middle two.
func median(sorted []float64) float64 {
	half := len(sorted) / halves
	if len(sorted)%halves == odd {
		return sorted[half]
	}

	return (sorted[half-previous] + sorted[half]) / halves
}
