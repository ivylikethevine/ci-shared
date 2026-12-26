// Package gh reads GitHub's API through `gh api`, with whatever token gh
// holds or GH_TOKEN names, and tries a call again when GitHub answered it
// with a 5xx.
package gh

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const (
	// PerPage is the most items a listing's page holds.
	PerPage = 100
	// firstPage is a listing's first page.
	firstPage = 1
	// firstRetry and secondRetry are the waits before each new try of a call
	// GitHub answered with a 5xx.
	firstRetry  = time.Second
	secondRetry = 3 * time.Second
)

// serverError is how gh reports a 5xx, worth another try.
var serverError = regexp.MustCompile(`HTTP 5\d\d`)

// Error is a call gh did not complete: the endpoint and gh's reason.
type Error struct {
	Endpoint string
	Reason   string
}

func (e *Error) Error() string { return e.Endpoint + ": " + e.Reason }

// answer is what gh printed for a GET, its stderr trimmed, and how it exited.
type answer struct {
	body   []byte
	reason string
	err    error
}

func call(endpoint string) answer {
	var stdout, stderr bytes.Buffer

	//nolint:gosec // gh's own argument: no shell reads the endpoint
	cmd := exec.CommandContext(context.Background(), "gh", "api", endpoint)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	return answer{body: stdout.Bytes(), reason: strings.TrimSpace(stderr.String()), err: err}
}

// Get decodes the answer to a GET of the endpoint into the value.
func Get(endpoint string, into any) error {
	got := call(endpoint)
	for _, delay := range []time.Duration{firstRetry, secondRetry} {
		if got.err == nil || !serverError.MatchString(got.reason) {
			break
		}

		time.Sleep(delay)

		got = call(endpoint)
	}

	if got.err != nil {
		return &Error{Endpoint: endpoint, Reason: cmp.Or(got.reason, got.err.Error())}
	}

	err := json.Unmarshal(got.body, into)
	if err != nil {
		return fmt.Errorf("%s: %w", endpoint, err)
	}

	return nil
}

// Pages is every item of the listing at path, read a page at a time: each
// page's key, or each page itself when key is empty. A query ends in "&".
func Pages[T any](path, key, query string) ([]T, error) {
	var items []T

	for page := firstPage; ; page++ {
		endpoint := fmt.Sprintf("%s?%sper_page=%d&page=%d", path, query, PerPage, page)

		batch, err := onePage[T](endpoint, key)
		if err != nil {
			return nil, err
		}

		items = append(items, batch...)
		if len(batch) < PerPage {
			return items, nil
		}
	}
}

// onePage is the items of one page of a listing.
func onePage[T any](endpoint, key string) ([]T, error) {
	if key == "" {
		var batch []T

		err := Get(endpoint, &batch)

		return batch, err
	}

	var page map[string][]T

	err := Get(endpoint, &page)

	return page[key], err
}
