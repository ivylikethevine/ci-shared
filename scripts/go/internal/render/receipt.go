package render

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"

	"ci-shared/scripts/go/internal/repos"
)

// Receipt is one path a target receives: the values its own template table
// gives it, and whether it renders as a template, which a path does that
// carries a marker or __repo__ or has values of its own.
type Receipt struct {
	Path     string
	Own      map[string]string
	Template bool
}

// Marked reads the paths of files/ for markers, each once however many
// targets receive it.
type Marked struct {
	root string
	read map[string]bool
}

// NewMarked is a Marked over the tree at root.
func NewMarked(root string) *Marked { return &Marked{root: root, read: map[string]bool{}} }

// Shared is the file at path under the tree's files/.
func Shared(root, path string) string { return filepath.Join(root, "files", path) }

// Receipts are the paths the target receives, in its order.
func (m *Marked) Receipts(target *repos.Target) ([]Receipt, error) {
	found := make([]Receipt, none, len(target.Files))

	for _, path := range target.Files {
		own := target.Templates[path]

		template := len(own) > none
		if !template {
			marked, err := m.marked(path)
			if err != nil {
				return nil, err
			}

			template = marked
		}

		found = append(found, Receipt{Path: path, Own: own, Template: template})
	}

	return found, nil
}

// marked is whether files/PATH carries a marker or __repo__, read once.
func (m *Marked) marked(path string) (bool, error) {
	if marked, done := m.read[path]; done {
		return marked, nil
	}

	data, err := os.ReadFile(Shared(m.root, path))
	if err != nil {
		return false, fmt.Errorf("rows: %w", err)
	}

	m.read[path] = IsTemplate(data)

	return m.read[path], nil
}

// File is the path as the target receives it: a template rendered with the
// target's name, its values and the path's own, anything else as it is.
func File(root string, target *repos.Target, receipt *Receipt) ([]byte, error) {
	name := Shared(root, receipt.Path)

	data, err := os.ReadFile(name) //nolint:gosec // a path of the tree's files/
	if err != nil {
		return nil, fmt.Errorf("render: %w", err)
	}

	if !receipt.Template {
		return data, nil
	}

	values := map[string]string{RepoKey: target.Name}
	maps.Copy(values, target.Values)
	maps.Copy(values, receipt.Own)

	rendered, err := Render(name, data, values)

	return []byte(rendered), err
}
