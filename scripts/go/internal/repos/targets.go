package repos

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	// baseGroup is the group of paths most targets receive, what `base = true`
	// names.
	baseGroup = "_base"
	// groupMark starts a group's file name, which is no target.
	groupMark = "_"
	extension = ".toml"
	slash     = "/"
	// the keys of a target's file read in more than one place.
	keyBase      = "base"
	keyFiles     = "files"
	keySkip      = "skip"
	keyTemplates = "templates"
	keyValues    = "values"
	// selfFile is this repository's own entry.
	selfFile = "rulesets/self.toml"
)

// read is every target, sorted by name, and this repository's own entry, nil
// without one.
func (s *source) read() ([]Target, *Entry) {
	stems := s.repoFiles()
	names := slices.DeleteFunc(slices.Clone(stems), isGroup)

	if len(names) == none {
		s.problems = append(s.problems, "repos/ holds no <name>.toml")
	}

	groups := s.readGroups(slices.DeleteFunc(stems, isTarget))
	targets := make([]Target, none, len(names))

	for _, name := range names {
		if found := s.readTarget(name, groups); found != nil {
			targets = append(targets, *found)
		}
	}

	self := s.readSelf()
	s.checkSecrets(targets, self)

	return targets, self
}

// isGroup is whether a file of repos/ is a group, by its stem, and isTarget
// whether it is a target.
func isGroup(stem string) bool { return strings.HasPrefix(stem, groupMark) }

func isTarget(stem string) bool { return !isGroup(stem) }

// repoFiles are the stems of repos/'s TOML files, sorted.
func (s *source) repoFiles() []string {
	files, err := os.ReadDir(filepath.Join(s.root, "repos"))
	if err != nil {
		s.problems = append(s.problems, err.Error())
	}

	var stems []string

	for _, found := range files {
		if stem, isToml := strings.CutSuffix(found.Name(), extension); isToml {
			stems = append(stems, stem)
		}
	}

	return stems
}

func repoFile(stem string) string { return "repos/" + stem + extension }

// readGroups are each repos/_<group>.toml's paths by stem, which a target
// naming the group in `base` receives less its `skip`.
func (s *source) readGroups(stems []string) map[string][]string {
	groups := map[string][]string{}

	for _, stem := range stems {
		opened, data, ok := s.open(repoFile(stem), keyFiles)
		if !ok {
			continue
		}

		groups[stem] = opened.pathsAt(data, keyFiles)
		opened.checkShared(groups[stem])
	}

	return groups
}

// readTarget is the target of that name, nil when its file cannot be read.
func (s *source) readTarget(name string, groups map[string][]string) *Target {
	opened, data, ok := s.open(repoFile(name),
		"repository", "sync_branch", keyBase, keySkip, keyFiles, keyValues, keyTemplates,
		"rulesets", "immutable_releases", "canary")
	if !ok {
		return nil
	}

	repository := opened.repositoryOf(data)
	if repository != "" && !strings.HasSuffix(repository, slash+name) {
		opened.problemf("repository '%s' does not end in the file's name", repository)
	}

	branch := orZero[string](data["sync_branch"])
	if branch != "main" && branch != "dev" {
		opened.problemf("sync_branch must be one of main, dev")
	}

	files := opened.received(data, groups)
	values := opened.templateValues(keyValues, opened.tableAt(keyValues, data, keyValues))

	return &Target{
		Entry:      opened.entryOf(name, repository, data),
		SyncBranch: branch,
		Files:      files,
		Values:     values,
		Templates:  opened.templates(data, files, values),
		Canary:     opened.canary(data),
	}
}

// canary is scripts/canary.sh's command: no shell between, so a word is one
// argument.
func (f file) canary(data table) []string {
	const must = "canary must be a list of words, a command and its arguments"

	words := f.wordsAt(data, "canary", must)
	if slices.Contains(words, "") {
		f.problemf(must)
	}

	return words
}

// received are the paths a target gets, sorted: its own and its base groups',
// less its `skip`.
func (f file) received(data table, groups map[string][]string) []string {
	files := f.pathsAt(data, keyFiles)
	f.checkShared(files)

	names := f.baseGroups(data, groups)
	skip := f.pathsAt(data, keySkip)

	if len(skip) > none && len(names) == none {
		f.problemf("skip needs base")
	}

	var base []string
	for _, name := range names {
		base = append(base, groups[name]...)
	}

	f.reportEach(without(skip, base), "skip %s is not in its base")
	f.reportEach(without(files, without(files, base)), "%s is in its base too")

	files = append(files, without(base, skip)...)
	slices.Sort(files)

	return slices.Compact(files)
}

// baseGroups are the groups `base` names: `true` is the one group most targets
// take, `false` or no key none.
func (f file) baseGroups(data table, groups map[string][]string) []string {
	if most, isBool := data[keyBase].(bool); isBool {
		if most {
			return []string{baseGroup}
		}

		return nil
	}

	names := f.wordsAt(data, keyBase,
		"base must be true, false or a list of repos/_<group>.toml stems")
	for _, name := range names {
		if _, known := groups[name]; !known {
			f.problemf("base names %s, but there is no %s", name, repoFile(name))
		}
	}

	return names
}

// templates are the values each path's template takes besides the target's
// own `values`.
func (f file) templates(
	data table, files []string, values map[string]string,
) map[string]map[string]string {
	tables, found := f.tableAt(keyTemplates, data, keyTemplates), map[string]map[string]string{}
	shared := sortedKeys(values)

	for _, path := range sortedKeys(tables) {
		label := "templates.'" + path + "'"
		if !slices.Contains(files, path) {
			f.problemf("%s is not in files", label)
		}

		found[path] = f.templateValues(label, f.tableAt(label, tables, path))

		own := sortedKeys(found[path])
		for _, key := range without(own, without(own, shared)) {
			f.problemf("%s.%s is set in values too", label, key)
		}
	}

	return found
}

// readSelf is this repository's own entry, nil without its file.
func (s *source) readSelf() *Entry {
	_, err := os.Stat(filepath.Join(s.root, selfFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}

	opened, data, ok := s.open(selfFile, "repository", "rulesets", "immutable_releases")
	if !ok {
		return nil
	}

	repository := opened.repositoryOf(data)
	_, name, _ := strings.Cut(repository, slash)
	own := opened.entryOf(name, repository, data)

	return &own
}

// checkSecrets reports two entries whose tokens would share a secret.
// Repositories cannot collide: each target ends in its file's name, and this
// repository's name is no target's.
func (s *source) checkSecrets(targets []Target, self *Entry) {
	owners := map[string]string{}
	claim := func(where, secret string) {
		if owner, taken := owners[secret]; taken {
			file{s, where}.problemf("its token secret %s is also %s's", secret, owner)

			return
		}

		owners[secret] = where
	}

	for index := range targets {
		claim(repoFile(targets[index].Name), targets[index].TokenSecret)
	}

	if self != nil {
		claim(selfFile, self.TokenSecret)
	}
}

// tokenSecret is the name of the secret holding a repository's sync token.
func tokenSecret(name string) string {
	return "SYNC_TOKEN_" +
		strings.ToUpper(regexp.MustCompile(`[^A-Za-z0-9]`).ReplaceAllString(name, "_"))
}
