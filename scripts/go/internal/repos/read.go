// Package repos reads and validates the tree's repos/<name>.toml files and
// rulesets/self.toml.
//
// Each entry is the file's table with `name` (the file's stem) and
// `token_secret` (SYNC_TOKEN_<NAME>, the secret holding its sync token) added
// and every optional key filled in. A target also receives the `files` of each
// group its `base` names (`true` is repos/_base.toml, a list names
// repos/_<group>.toml stems), less those its `skip` names, sorted with its own
// `files`; `values` are template values every template it receives takes;
// `canary` is the command scripts/canary.sh runs in it, [] for none. A repos/
// file starting with _ is a group, no target. rulesets/self.toml holds this
// repository's own values in the shared main ruleset, named after its
// repository; it is no target.
package repos

// none is the length of an empty list.
const none = 0

// Read is every target of the tree at root, sorted by name, this repository's
// own entry (nil without one), and one line per problem in any file, an
// unknown key included. A caller acts on neither entry while there are
// problems.
func Read(root string) ([]Target, *Entry, []string) {
	src := &source{root: root, problems: nil}
	targets, self := src.read()

	return targets, self, src.problems
}
