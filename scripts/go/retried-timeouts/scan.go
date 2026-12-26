package main

import (
	"cmp"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strings"
	"time"

	"ci-shared/scripts/go/internal/cli"
	"ci-shared/scripts/go/internal/gh"
)

const (
	// searchLimit is the most runs the runs endpoint returns for one
	// filtered search.
	searchLimit = 1000
	// stampFormat is how a search spells a time, in UTC.
	stampFormat = "2006-01-02T15:04:05Z"
	// halves splits a span in two.
	halves = 2
	// firstAttempt is a run's first attempt.
	firstAttempt = 1
	// none is the length of an empty list.
	none = 0
)

// timeoutNote is an annotation saying the job, or one of its steps, ran out
// of time.
var timeoutNote = regexp.MustCompile(
	`^(?:The job\b.*exceeded the maximum execution time|The action .* has timed out after)`)

type repository struct {
	Name     string `json:"name"`
	FullName string `json:"full_name"`
	Fork     bool   `json:"fork"`
	Archived bool   `json:"archived"`
}

type run struct {
	ID         int64  `json:"id"`
	Name       string `json:"name"`
	Event      string `json:"event"`
	HeadBranch string `json:"head_branch"`
	HeadSHA    string `json:"head_sha"`
	HTMLURL    string `json:"html_url"`
	RunAttempt int    `json:"run_attempt"`
}

type step struct {
	Name        string    `json:"name"`
	Conclusion  string    `json:"conclusion"`
	CompletedAt time.Time `json:"completed_at"`
}

type job struct {
	ID          int64     `json:"id"`
	Name        string    `json:"name"`
	Conclusion  string    `json:"conclusion"`
	RunAttempt  int       `json:"run_attempt"`
	StartedAt   time.Time `json:"started_at"`
	CompletedAt time.Time `json:"completed_at"`
	Labels      []string  `json:"labels"`
	Steps       []step    `json:"steps"`
}

type annotation struct {
	Message string `json:"message"`
}

// recovery is a pass and the failed executions of its job before it.
type recovery struct {
	failed []job
	passed job
}

// timedOut is a failed execution that ran out of time, and the reason given.
type timedOut struct {
	job     job
	message string
}

func stamp(when time.Time) string { return when.UTC().Format(stampFormat) }

// end is when the job ended, or its start when it has no end.
func (j *job) end() time.Time {
	if j.CompletedAt.IsZero() {
		return j.StartedAt
	}

	return j.CompletedAt
}

// runsBetween is the runs created in the span, halving it while it passes the
// search limit.
func runsBetween(repo string, start, end time.Time) ([]run, error) {
	path := "repos/" + repo + "/actions/runs"
	query := fmt.Sprintf("created=%s..%s&exclude_pull_requests=true&", stamp(start), stamp(end))

	var probe struct {
		TotalCount int `json:"total_count"`
	}

	err := gh.Get(path+"?"+query+"per_page=1", &probe)
	if err != nil {
		return nil, err
	}

	if probe.TotalCount <= searchLimit {
		return gh.Pages[run](path, "workflow_runs", query)
	}

	half := time.Duration(math.Floor(end.Sub(start).Seconds()/halves)) * time.Second
	middle := start.Add(half)

	early, err := runsBetween(repo, start, middle)
	if err != nil {
		return nil, err
	}

	late, err := runsBetween(repo, middle.Add(time.Second), end)

	return append(early, late...), err
}

// executions is each job name's real executions in attempt order, without
// copied ones or skips, the names in the order they first ran.
func executions(jobs []job) [][]job {
	sorted := slices.Clone(jobs)
	slices.SortStableFunc(sorted, func(a, b job) int {
		return cmp.Compare(a.RunAttempt, b.RunAttempt)
	})

	type copied struct {
		name    string
		started int64
	}

	seen := map[copied]bool{}
	places := map[string]int{}

	var named [][]job

	for i := range sorted {
		ran := &sorted[i]

		key := copied{name: ran.Name, started: ran.StartedAt.UnixNano()}
		if ran.Conclusion == "skipped" || seen[key] {
			continue
		}

		seen[key] = true

		place, known := places[ran.Name]
		if !known {
			place = len(named)
			places[ran.Name] = place

			named = append(named, nil)
		}

		named[place] = append(named[place], *ran)
	}

	return named
}

// recoveries is each pass that follows failures, with those failures.
func recoveries(ran []job) []recovery {
	var found []recovery

	var failed []job

	for i := range ran {
		switch {
		case ran[i].Conclusion != "success":
			failed = append(failed, ran[i])
		case len(failed) > none:
			found = append(found, recovery{failed: failed, passed: ran[i]})
			failed = nil
		default:
		}
	}

	return found
}

// timeoutMessage is why the job timed out, or "" when it did not.
func timeoutMessage(repo string, failed *job) (string, error) {
	notes, err := gh.Pages[annotation](
		fmt.Sprintf("repos/%s/check-runs/%d/annotations", repo, failed.ID), "", "")
	if err != nil {
		return "", err
	}

	for _, note := range notes {
		if timeoutNote.MatchString(note.Message) {
			return note.Message, nil
		}
	}

	if failed.Conclusion == "timed_out" {
		return "conclusion: timed_out", nil
	}

	return "", nil
}

// attemptJobs is every attempt's jobs of the run, one listing per attempt:
// the all-attempts one answers 502 past its first page on big runs.
func attemptJobs(repo string, retried *run) ([]job, error) {
	var jobs []job

	for attempt := firstAttempt; attempt <= retried.RunAttempt; attempt++ {
		path := fmt.Sprintf("repos/%s/actions/runs/%d/attempts/%d/jobs", repo, retried.ID, attempt)

		listed, err := gh.Pages[job](path, "jobs", "")
		if err != nil {
			return nil, err
		}

		jobs = append(jobs, listed...)
	}

	return jobs, nil
}

// scanRun is the entries of the run's jobs that timed out and passed within
// the retries.
func scanRun(repo string, retried *run, maxRetries int) ([]entry, error) {
	jobs, err := attemptJobs(repo, retried)
	if err != nil {
		return nil, err
	}

	var backs []recovery
	for _, ran := range executions(jobs) {
		backs = append(backs, recoveries(ran)...)
	}

	return recovered(repo, retried, backs, maxRetries)
}

// recovered is the entries of the recoveries within the retries whose
// failures ran out of time.
func recovered(repo string, retried *run, backs []recovery, maxRetries int) ([]entry, error) {
	var found []entry

	for i := range backs {
		back := &backs[i]
		if len(back.failed) > maxRetries {
			continue
		}

		out, err := timeouts(repo, back.failed)
		if err != nil {
			return nil, err
		}

		if len(out) > none {
			found = append(found, newEntry(repo, retried, back, out))
		}
	}

	return found, nil
}

// timeouts is the failed executions that ran out of time.
func timeouts(repo string, failed []job) ([]timedOut, error) {
	var out []timedOut

	for index := range failed {
		message, err := timeoutMessage(repo, &failed[index])
		if err != nil {
			return nil, err
		}

		if message != "" {
			out = append(out, timedOut{job: failed[index], message: message})
		}
	}

	return out, nil
}

// scanRepo is what the repository's retried runs hold, printing its count and
// each run it could not read, and whether it read them all.
func scanRepo(
	repo string, call *options, end time.Time, stderr *cli.Writer,
) ([]entry, bool, error) {
	runs, err := runsBetween(repo, call.start, end)
	if err != nil {
		return nil, false, err
	}

	retried := slices.DeleteFunc(slices.Clone(runs), func(each run) bool {
		return each.RunAttempt <= firstAttempt
	})
	stderr.Print(fmt.Sprintf("%s: %d retried runs of %d", repo, len(retried), len(runs)))

	var found []entry

	read := true

	for i := range retried {
		entries, err := scanRun(repo, &retried[i], call.maxRetries)
		if err != nil {
			stderr.Print(err.Error())

			read = false
		}

		found = append(found, entries...)
	}

	return found, read, nil
}

// selectRepos is the full names of the owned repositories the names give, or
// of every owned one that is neither a fork nor archived.
func selectRepos(names []string) ([]string, error) {
	owned, err := gh.Pages[repository]("user/repos", "", "affiliation=owner&")
	if err != nil {
		return nil, err
	}

	if len(names) == none {
		return kept(owned), nil
	}

	return chosen(owned, names)
}

// kept is the full names of the owned repositories that are neither forks
// nor archived.
func kept(owned []repository) []string {
	var all []string

	for _, repo := range owned {
		if !repo.Fork && !repo.Archived {
			all = append(all, repo.FullName)
		}
	}

	return all
}

// chosen is the full names of the owned repositories the names give, each a
// name or a full name.
func chosen(owned []repository, names []string) ([]string, error) {
	known := map[string]string{}
	for _, repo := range owned {
		known[repo.Name] = repo.FullName
		known[repo.FullName] = repo.FullName
	}

	full := make([]string, none, len(names))

	var unknown []string

	for _, name := range names {
		found, ok := known[name]
		if !ok {
			unknown = append(unknown, name)
		}

		full = append(full, found)
	}

	if len(unknown) > none {
		return nil, fmt.Errorf("%w: %s", errUnowned, strings.Join(unknown, ", "))
	}

	return full, nil
}
