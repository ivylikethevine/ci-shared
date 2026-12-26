package repos

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

var (
	// ErrNoTarget is a name no entry has.
	ErrNoTarget = errors.New("no target")
	// ErrNoToken is an entry with no token to read it with.
	ErrNoToken = errors.New("no token")
)

// Covered is a repository the rulesets and protection checks cover: a
// target, or this repository, whose main alone they cover.
type Covered struct {
	Entry

	Self bool
}

// CoveredOf is each target, then this repository when it has an entry.
func CoveredOf(targets []Target, self *Entry) []Covered {
	covered := make([]Covered, none, len(targets))
	for i := range targets {
		covered = append(covered, Covered{Entry: targets[i].Entry, Self: false})
	}

	if self != nil {
		covered = append(covered, Covered{Entry: *self, Self: true})
	}

	return covered
}

// Named is the covered entry with the name, or nil.
func Named(covered []Covered, name string) *Covered {
	place := slices.IndexFunc(covered, func(each Covered) bool { return each.Name == name })
	if place < none {
		return nil
	}

	return &covered[place]
}

// Choose is the entries the names give, in the entries' order, or all of
// them when there are no names; a name that is none of them fails, named.
func Choose(covered []Covered, names []string) ([]Covered, error) {
	var unknown []string

	for _, name := range names {
		if Named(covered, name) == nil {
			unknown = append(unknown, name)
		}
	}

	if len(unknown) > none {
		return nil, fmt.Errorf("repos/ has %w %s", ErrNoTarget, strings.Join(unknown, ", "))
	}

	return slices.DeleteFunc(slices.Clone(covered), func(each Covered) bool {
		return len(names) > none && !slices.Contains(names, each.Name)
	}), nil
}

// ChooseTargets is the targets the names give, in the targets' order, or all
// of them when there are no names; a name that is no target fails, named.
func ChooseTargets(targets []Target, names []string) ([]*Target, error) {
	covered, err := Choose(CoveredOf(targets, nil), names)

	chosen := make([]*Target, none, len(covered))
	for i := range targets {
		if Named(covered, targets[i].Name) != nil {
			chosen = append(chosen, &targets[i])
		}
	}

	return chosen, err
}

// Token is the entry's sync token from its secret's variable, else the
// fallback, the token the program started with.
func (e *Entry) Token(fallback string) (string, error) {
	token := cmp.Or(os.Getenv(e.TokenSecret), fallback)
	if token == "" {
		return "", fmt.Errorf("%w: %s is not set", ErrNoToken, e.TokenSecret)
	}

	return token, nil
}
