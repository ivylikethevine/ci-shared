package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"ci-shared/scripts/go/internal/cli"
)

const (
	// shortEscapes are the characters a JSON string escapes as a backslash
	// and shortLetters' letter at the same place.
	shortEscapes = "\b\f\n\r\t"
	shortLetters = "bfnrt"
	// maxBMP is the last character a JSON string escapes as one \u.
	maxBMP = 0xffff
	// decimal is the base a number is spelled in, and the tenths in one;
	// oneDecimal is the digits a count of minutes keeps after the point.
	decimal    = 10
	oneDecimal = 1
	// doubleBits is the size of a float64.
	doubleBits = 64
	// notFound is an index search that found nothing.
	notFound = -1
	// logMode and dirMode are the log's and its folder's permissions.
	logMode = 0o600
	dirMode = 0o750
	// columnGap separates a table's columns, and underline is the row after
	// the headers.
	columnGap = "  "
	underline = 1
	// firstItem is a list's first item, and afterSlash where a full name's
	// own name starts after its slash.
	firstItem  = 0
	afterSlash = 1
	// logFailed is a failure to read or write the log.
	logFailed = "log: %w"
)

// tenths is a count of minutes to one decimal, as the log spells it.
type tenths int64

// entry is a job that timed out and passed when rerun: one line of the log.
type entry struct {
	Repository      string `json:"repository"`
	RunID           int64  `json:"run_id"`
	Workflow        string `json:"workflow"`
	Job             string `json:"job"`
	JobID           int64  `json:"job_id"`
	Event           string `json:"event"`
	Branch          string `json:"branch"`
	SHA             string `json:"sha"`
	Runner          string `json:"runner"`
	TimedOutAt      string `json:"timed_out_at"`
	Step            string `json:"step"`
	Message         string `json:"message"`
	Retries         int    `json:"retries"`
	Timeouts        int    `json:"timeouts"`
	PassedAttempt   int    `json:"passed_attempt"`
	Outcome         string `json:"outcome"`
	ActiveMinutes   tenths `json:"active_minutes"`
	RecordedMinutes tenths `json:"recorded_minutes"`
	FailedMinutes   tenths `json:"failed_minutes"`
	DelayMinutes    tenths `json:"delay_minutes"`
	URL             string `json:"url"`
}

// entryKey is what tells one entry from another.
type entryKey struct {
	repository string
	runID      int64
	job        string
	passed     int
}

// field is one key and its spelled value, of an entry's line.
type field struct {
	key, value string
}

// roundTenths is the minutes rounded to one decimal, to the nearest and a
// tie to the even tenth, from their exact value.
func roundTenths(minutes float64) tenths {
	var count tenths

	for _, digit := range strconv.FormatFloat(minutes, 'f', oneDecimal, doubleBits) {
		if unicode.IsDigit(digit) {
			count = count*decimal + tenths(digit-'0')
		}
	}

	return count
}

// minutesBetween is the span in tenths of minutes, none when it ends before
// its start.
func minutesBetween(start, end time.Time) tenths {
	return roundTenths(max(end.Sub(start).Minutes(), none))
}

func (t tenths) String() string { return fmt.Sprintf("%d.%d", t/decimal, t%decimal) }

// UnmarshalJSON reads the log's number of minutes.
func (t *tenths) UnmarshalJSON(data []byte) error {
	var minutes float64

	err := json.Unmarshal(data, &minutes)
	*t = roundTenths(minutes)

	if err != nil {
		return fmt.Errorf("minutes: %w", err)
	}

	return nil
}

// outcome is how far the steps GitHub heard about got.
func outcome(ran *job) string {
	ended := func(done step) bool { return !done.CompletedAt.IsZero() }
	switch {
	case !slices.ContainsFunc(ran.Steps, ended):
		return "no steps"
	case slices.ContainsFunc(ran.Steps, func(done step) bool {
		return done.Name == "Complete job" && ended(done)
	}):
		return "finished"
	default:
		return "stopped"
	}
}

// activeMinutes runs from the job's start to the last step GitHub recorded
// as done.
func activeMinutes(ran *job) tenths {
	last := ran.StartedAt

	for i := range ran.Steps {
		if ran.Steps[i].CompletedAt.After(last) {
			last = ran.Steps[i].CompletedAt
		}
	}

	return minutesBetween(ran.StartedAt, last)
}

// failedStep is the name of the job's first failed step, or "".
func failedStep(ran *job) string {
	place := slices.IndexFunc(ran.Steps, func(done step) bool {
		return done.Conclusion == "failure"
	})
	if place == notFound {
		return ""
	}

	return ran.Steps[place].Name
}

func newEntry(repo string, retried *run, back *recovery, out []timedOut) entry {
	first := &out[firstItem].job

	var failed tenths
	for i := range back.failed {
		failed += minutesBetween(back.failed[i].StartedAt, back.failed[i].end())
	}

	return entry{
		Repository:      repo,
		RunID:           retried.ID,
		Workflow:        retried.Name,
		Job:             first.Name,
		JobID:           first.ID,
		Event:           retried.Event,
		Branch:          retried.HeadBranch,
		SHA:             retried.HeadSHA,
		Runner:          strings.Join(first.Labels, ","),
		TimedOutAt:      first.StartedAt.Format(time.RFC3339),
		Step:            failedStep(first),
		Message:         out[firstItem].message,
		Retries:         len(back.failed),
		Timeouts:        len(out),
		PassedAttempt:   back.passed.RunAttempt,
		Outcome:         outcome(first),
		ActiveMinutes:   activeMinutes(first),
		RecordedMinutes: minutesBetween(first.StartedAt, first.end()),
		FailedMinutes:   failed,
		DelayMinutes:    minutesBetween(back.failed[firstItem].StartedAt, back.passed.end()),
		URL:             retried.HTMLURL,
	}
}

func (e *entry) key() entryKey {
	return entryKey{repository: e.Repository, runID: e.RunID, job: e.Job, passed: e.PassedAttempt}
}

// line is the entry as Python's json.dumps spells it, so the log reads the
// same whichever wrote it.
func (e *entry) line() string {
	pairs := []field{
		{"repository", jsonString(e.Repository)},
		{"run_id", strconv.FormatInt(e.RunID, decimal)},
		{"workflow", jsonString(e.Workflow)},
		{"job", jsonString(e.Job)},
		{"job_id", strconv.FormatInt(e.JobID, decimal)},
		{"event", jsonString(e.Event)},
		{"branch", jsonString(e.Branch)},
		{"sha", jsonString(e.SHA)},
		{"runner", jsonString(e.Runner)},
		{"timed_out_at", jsonString(e.TimedOutAt)},
		{"step", jsonString(e.Step)},
		{"message", jsonString(e.Message)},
		{"retries", strconv.Itoa(e.Retries)},
		{"timeouts", strconv.Itoa(e.Timeouts)},
		{"passed_attempt", strconv.Itoa(e.PassedAttempt)},
		{"outcome", jsonString(e.Outcome)},
		{"active_minutes", e.ActiveMinutes.String()},
		{"recorded_minutes", e.RecordedMinutes.String()},
		{"failed_minutes", e.FailedMinutes.String()},
		{"delay_minutes", e.DelayMinutes.String()},
		{"url", jsonString(e.URL)},
	}

	fields := make([]string, none, len(pairs))
	for _, pair := range pairs {
		fields = append(fields, jsonString(pair.key)+": "+pair.value)
	}

	return "{" + strings.Join(fields, ", ") + "}"
}

// jsonString is the text as a JSON string in ASCII alone.
func jsonString(text string) string {
	parts := make([]string, none, len(text))
	for _, char := range text {
		parts = append(parts, jsonChar(char))
	}

	return `"` + strings.Join(parts, "") + `"`
}

func jsonChar(char rune) string {
	if place := strings.IndexRune(shortEscapes, char); place != notFound {
		return `\` + shortLetters[place:place+oneDecimal]
	}

	switch {
	case char == '"' || char == '\\':
		return `\` + string(char)
	case char >= ' ' && char <= '~':
		return string(char)
	case char > maxBMP:
		high, low := utf16.EncodeRune(char)

		return fmt.Sprintf(`\u%04x\u%04x`, high, low)
	default:
		return fmt.Sprintf(`\u%04x`, char)
	}
}

// readLog is the log's entries, none when it does not exist.
func readLog(path string) ([]entry, error) {
	//nolint:gosec // the log the caller names, read as data
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf(logFailed, err)
	}

	var entries []entry

	number := none

	for line := range bytes.Lines(data) {
		number++

		var read entry

		err := json.Unmarshal(line, &read)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, number, err)
		}

		entries = append(entries, read)
	}

	return entries, nil
}

// appendLog adds the entries to the log, creating it and its folder when
// they do not exist.
func appendLog(path string, entries []entry) error {
	//nolint:gosec // the log the caller names
	err := os.MkdirAll(filepath.Dir(path), dirMode)
	if err != nil {
		return fmt.Errorf(logFailed, err)
	}

	//nolint:gosec // the log the caller names
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, logMode)
	if err != nil {
		return fmt.Errorf(logFailed, err)
	}

	lines := make([]string, none, len(entries))
	for i := range entries {
		lines = append(lines, entries[i].line()+"\n")
	}

	_, err = file.WriteString(strings.Join(lines, ""))

	return errors.Join(err, file.Close())
}

// table prints the rows under the headers, each column as wide as its widest
// cell.
func table(stdout *cli.Writer, headers []string, rows [][]string) {
	all := append([][]string{headers}, rows...)
	widths := make([]int, len(headers))

	for _, cells := range all {
		for column, cell := range cells {
			widths[column] = max(widths[column], utf8.RuneCountInString(cell))
		}
	}

	rule := make([]string, len(widths))
	for column, width := range widths {
		rule[column] = strings.Repeat("-", width)
	}

	for _, cells := range slices.Insert(all, underline, rule) {
		padded := make([]string, len(cells))
		for column, cell := range cells {
			padded[column] = cell + strings.Repeat(" ", widths[column]-utf8.RuneCountInString(cell))
		}

		stdout.Print(strings.TrimRightFunc(strings.Join(padded, columnGap), unicode.IsSpace))
	}
}

// shortName is a repository's name without its owner.
func shortName(fullName string) string {
	return fullName[strings.LastIndex(fullName, "/")+afterSlash:]
}

func printNew(stdout *cli.Writer, entries []entry) {
	rows := make([][]string, none, len(entries))
	for i := range entries {
		added := &entries[i]
		rows = append(rows, []string{
			added.TimedOutAt, shortName(added.Repository), added.Workflow, added.Job,
			strconv.Itoa(added.Retries), added.ActiveMinutes.String(),
			added.RecordedMinutes.String(), added.Outcome,
		})
	}

	table(stdout, []string{
		"Timed out (UTC)", "Repository", "Workflow", "Job", "Retries", "Active minutes",
		"Recorded minutes", "Outcome",
	}, rows)
}

// totals are one repository's sums over the log.
type totals struct {
	jobs           int
	outcomes       map[string]int
	failed, delays tenths
}

func printTotals(stdout *cli.Writer, entries []entry) {
	byRepo := map[string]*totals{}

	for i := range entries {
		logged := &entries[i]

		sum, ok := byRepo[logged.Repository]
		if !ok {
			sum = &totals{jobs: none, outcomes: map[string]int{}, failed: none, delays: none}
			byRepo[logged.Repository] = sum
		}

		sum.jobs++
		sum.outcomes[logged.Outcome]++
		sum.failed += logged.FailedMinutes
		sum.delays += logged.DelayMinutes
	}

	rows := make([][]string, none, len(byRepo))

	for _, repo := range slices.Sorted(maps.Keys(byRepo)) {
		sum := byRepo[repo]
		rows = append(rows, []string{
			shortName(repo), strconv.Itoa(sum.jobs), strconv.Itoa(sum.outcomes["finished"]),
			strconv.Itoa(sum.outcomes["stopped"]), strconv.Itoa(sum.outcomes["no steps"]),
			sum.failed.String(), sum.delays.String(),
		})
	}

	table(stdout, []string{
		"Repository", "Jobs", "Finished", "Stopped", "No steps", "Failed minutes",
		"Delay minutes",
	}, rows)
}
