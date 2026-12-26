package main

import (
	"fmt"
	"os"
	"strings"

	"ci-shared/scripts/go/internal/render"
)

const (
	// encodedSpace is a space in a value as a row carries it.
	encodedSpace = "%20"
	space        = " "
	// firstLine is a file's first line's number, and outermost a block's
	// depth with none around it.
	firstLine = 1
	outermost = 1
)

// renderFile is files/PATH as one target receives it, given the KEY=VALUE
// pairs after PATH.
func renderFile(root string, args []string) (string, error) {
	name, pairs, values := render.Shared(root, args[first]), args[afterName:], map[string]string{}

	for _, pair := range pairs {
		key, value, found := strings.Cut(pair, "=")
		if !found {
			return "", errUsage
		}

		values[key] = strings.ReplaceAll(value, encodedSpace, space)
	}

	data, err := os.ReadFile(name) //nolint:gosec // the caller names the file to read
	if err != nil {
		return "", fmt.Errorf("render: %w", err)
	}

	if len(pairs) == none && !render.IsTemplate(data) {
		return string(data), nil
	}

	return render.Render(name, data, values)
}
