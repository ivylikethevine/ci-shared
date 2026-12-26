// Package gh calls GitHub's API through `gh api`, with whatever token gh
// holds or GH_TOKEN names. A read is tried again when GitHub answered it
// with a 5xx; a write is sent once.
package gh

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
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

// answer is what gh printed for a call, its stderr trimmed, and how it
// exited.
type answer struct {
	body   []byte
	reason string
	err    error
}

// Client calls gh with a token of its own as GH_TOKEN, or, with none, as the
// environment has it.
type Client struct {
	Token string
}

// Field is a field gh sends: as a string, or, Typed, as true, false or a
// number.
type Field struct {
	Key   string
	Value string
	Typed bool
}

// Request is a call that writes: its method, POST when empty, and the fields
// gh sends or a body it sends as JSON.
type Request struct {
	Method string
	Fields []Field
	Body   any
}

// Get decodes the answer to a GET of the endpoint into the value, with the
// environment's token.
func Get(endpoint string, into any) error { return Client{Token: ""}.Get(endpoint, into) }

// Get decodes the answer to a GET of the endpoint into the value.
func (c Client) Get(endpoint string, into any) error {
	args := []string{"api", endpoint}

	got := c.run(args, nil)
	for _, delay := range []time.Duration{firstRetry, secondRetry} {
		if got.err == nil || !serverError.MatchString(got.reason) {
			break
		}

		time.Sleep(delay)

		got = c.run(args, nil)
	}

	if got.err != nil {
		return &Error{Endpoint: endpoint, Reason: cmp.Or(got.reason, got.err.Error())}
	}

	return decode(endpoint, got.body, into)
}

// Send makes the request of the endpoint, and decodes the answer into the
// value, unless it is nil.
func (c Client) Send(endpoint string, request *Request, into any) error {
	input, err := encode(request.Body)

	got := answer{body: nil, reason: "", err: err}
	if err == nil {
		got = c.run(request.arguments(endpoint), input)
	}

	if got.err != nil {
		return &Error{Endpoint: endpoint, Reason: cmp.Or(got.reason, got.err.Error())}
	}

	if into == nil {
		return nil
	}

	return decode(endpoint, got.body, into)
}

// arguments are gh's for the request of the endpoint.
func (r *Request) arguments(endpoint string) []string {
	args := []string{"api"}
	if r.Method != "" {
		args = append(args, "-X", r.Method)
	}

	args = append(args, endpoint)

	for _, field := range r.Fields {
		flag := "-f"
		if field.Typed {
			flag = "-F"
		}

		args = append(args, flag, field.Key+"="+field.Value)
	}

	// a body goes on stdin alone: with --input, gh would send the fields in
	// the query string
	if r.Body != nil {
		args = append(args, "--input", "-")
	}

	return args
}

// encode is the body as JSON, or nothing for no body.
func encode(body any) ([]byte, error) {
	if body == nil {
		return nil, nil
	}

	return json.Marshal(body) //nolint:wrapcheck // Send names the endpoint
}

func decode(endpoint string, body []byte, into any) error {
	err := json.Unmarshal(body, into)
	if err != nil {
		return fmt.Errorf("%s: %w", endpoint, err)
	}

	return nil
}

// environment is what gh runs with: nil keeps the program's own.
func (c Client) environment() []string {
	if c.Token == "" {
		return nil
	}

	return append(os.Environ(), "GH_TOKEN="+c.Token)
}

func (c Client) run(args []string, input []byte) answer {
	var stdout, stderr bytes.Buffer

	//nolint:gosec // gh's own arguments: no shell reads them
	cmd := exec.CommandContext(context.Background(), "gh", args...)
	cmd.Env = c.environment()
	cmd.Stdin = bytes.NewReader(input)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()

	return answer{body: stdout.Bytes(), reason: strings.TrimSpace(stderr.String()), err: err}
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
