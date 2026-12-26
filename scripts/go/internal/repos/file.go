package repos

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/BurntSushi/toml"
)

// table is a TOML table as the decoder gives it.
type table = map[string]any

// source is the tree read, and every problem found in it, one line each.
type source struct {
	root     string
	problems []string
}

// file is one TOML file being read, by its place under the tree, which starts
// the line of each of its problems.
type file struct {
	src   *source
	where string
}

// open is the file at where under the tree and its table, its unknown keys
// reported; false when it cannot be read.
func (s *source) open(where string, allowed ...string) (file, table, bool) {
	opened, data := file{s, where}, table{}

	_, err := toml.DecodeFile(filepath.Join(s.root, where), &data)
	if err != nil {
		opened.problemf("%v", err)

		return opened, nil, false
	}

	opened.checkKeys("", data, allowed...)

	return opened, data, true
}

func (f file) problemf(format string, args ...any) {
	f.src.problems = append(f.src.problems, f.where+": "+fmt.Sprintf(format, args...))
}

// reportEach reports each word of the list with the format's one %s.
func (f file) reportEach(words []string, format string) {
	for _, word := range words {
		f.problemf(format, word)
	}
}

// checkKeys reports the table's keys that are not allowed; label is the
// table's name and a colon, or nothing for the whole file.
func (f file) checkKeys(label string, data table, allowed ...string) {
	f.reportEach(without(sortedKeys(data), allowed), label+"unknown key '%s'")
}

// tableAt is the table under key, empty when absent or, reported, when it is
// no table.
func (f file) tableAt(label string, parent table, key string) table {
	value, present := parent[key]
	if !present {
		return table{}
	}

	found, ok := value.(table)
	if !ok {
		f.problemf("%s must be a table", label)

		return table{}
	}

	return found
}

// boolAt is the boolean under key, false when absent or, reported, when it is
// none.
func (f file) boolAt(label string, parent table, key string) bool {
	value, present := parent[key]
	found, ok := value.(bool)

	if present && !ok {
		f.problemf("%s must be true or false", label)
	}

	return found
}

// wordsAt is the list of strings under key, empty when absent or, reported as
// must says, when it is none.
func (f file) wordsAt(parent table, key, must string) []string {
	value, present := parent[key]
	if !present {
		return []string{}
	}

	found, ok := asStrings(value)
	if !ok {
		f.problemf("%s", must)
	}

	return found
}

// pathsAt is the list of paths under key, its repeats reported.
func (f file) pathsAt(parent table, key string) []string {
	paths := f.wordsAt(parent, key, key+" must be a list of paths")
	seen, repeated := map[string]bool{}, map[string]bool{}

	for _, path := range paths {
		if seen[path] {
			repeated[path] = true
		}

		seen[path] = true
	}

	f.reportEach(sortedKeys(repeated), "%s is listed twice")

	return paths
}

// checkShared reports the paths files/ does not hold.
func (f file) checkShared(paths []string) {
	for _, path := range paths {
		info, err := os.Stat(filepath.Join(f.src.root, "files", path))
		if err != nil || !info.Mode().IsRegular() {
			f.problemf("%s is listed but files/%s does not exist", path, path)
		}
	}
}

// repositoryOf is the file's owner/name, empty and reported when it has none.
func (f file) repositoryOf(data table) string {
	repository, ok := data["repository"].(string)
	if !ok || !regexp.MustCompile(`^[A-Za-z0-9-]+/[A-Za-z0-9._-]+$`).MatchString(repository) {
		f.problemf("repository must be 'owner/name'")

		return ""
	}

	return repository
}

// templateValues are the table's values for a template: letters-and-_ keys,
// never `repo`, each a string ci_rows can carry.
func (f file) templateValues(label string, data table) map[string]string {
	values, letters := map[string]string{}, regexp.MustCompile(`^[A-Za-z_]+$`)

	for _, key := range sortedKeys(data) {
		switch {
		case !letters.MatchString(key):
			f.problemf("%s key '%s' is not letters and _", label, key)
		case key == "repo":
			f.problemf("%s.repo is set by the sync, from the file's name", label)
		default:
		}

		value, ok := data[key].(string)
		if !ok || !carried(value) {
			f.problemf(`%s.%s must be a string of single-spaced words without %%, &, \, *, ? or [`,
				label, key)
		}

		values[key] = value
	}

	return values
}

// carried is whether a template's value is single-spaced words ci_rows can
// carry: it spells a space %20, so none holds a %; the scripts split a row's
// pairs unquoted, where *, ? and [ would match files; and & and \, which a
// replacement may read as its own syntax, stay out of every value.
func carried(value string) bool {
	return !slices.ContainsFunc(strings.Split(value, " "), func(word string) bool {
		return word == "" || strings.ContainsFunc(word, func(char rune) bool {
			return unicode.IsSpace(char) || unicode.IsControl(char) ||
				strings.ContainsRune(`%&\*?[`, char)
		})
	})
}

// asStrings is a TOML list of strings, or false for anything else.
func asStrings(value any) ([]string, bool) {
	list, matches := value.([]any)
	found := make([]string, none, len(list))

	for _, item := range list {
		text, isText := item.(string)
		matches = matches && isText

		found = append(found, text)
	}

	if !matches {
		return []string{}, false
	}

	return found, true
}

// orZero is the value as a T, or T's zero value when it is none.
//
//nolint:ireturn // T is the caller's own concrete type, no interface
func orZero[T any](value any) T {
	found, ok := value.(T)
	if !ok {
		var zero T

		return zero
	}

	return found
}

// without are the words of the list that are not among the others.
func without(words, others []string) []string {
	return slices.DeleteFunc(slices.Clone(words), func(word string) bool {
		return slices.Contains(others, word)
	})
}

// sortedKeys are the map's keys, sorted.
func sortedKeys[V any](data map[string]V) []string {
	return slices.Sorted(maps.Keys(data))
}
