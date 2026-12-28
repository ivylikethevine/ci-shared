#!/usr/bin/env bash
# scripts/own_files.sh: writes this repository's copies of the shared files it
# uses, the workflows rendered with no values but codeql.yml, which takes
# `language=go`, tool-versions.yml, dependabot.yml, .gitignore, .gitleaks.toml
# and REUSE.toml for `repo=ci-shared`, and .golangci.yml for `repo=ci-shared`
# with the module's path, and --check fails when one is stale.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

fixture() {
  mkdir -p "$T/tree/.github/workflows"
  printf 'name: CodeQL\n# shared:if language\nlang: __language__\n# shared:endif\nactions: true\n' |
    t_shared .github/workflows/codeql.yml
  echo 'name: Link check' | t_shared .github/workflows/link-check.yml
  echo 'name: Scorecard' | t_shared .github/workflows/scorecard.yml
  printf 'name: Tool versions\n# shared:if repo=ci-shared\nhint: own\n# shared:else\nhint: target\n# shared:endif\n' |
    t_shared .github/workflows/tool-versions.yml
  printf 'version: 2\n# shared:if repo=a\na: true\n# shared:endif\n# shared:if repo=ci-shared\nown: true\n# shared:endif\n' |
    t_shared .github/dependabot.yml
  printf 'local/\n# shared:if repo=ci-shared\n/.vscode\n# shared:endif\n' | t_shared .gitignore
  printf '[extend]\n# shared:if repo=a\n[[allowlists]]\n# shared:endif\n' | t_shared .gitleaks.toml
  printf 'version = 1\n# shared:unless repo=ci-shared\ncoc = true\n# shared:endif\n' | t_shared REUSE.toml
  printf 'allow:\n# shared:if repo=a\n- a/dep\n# shared:endif\n# shared:if repo=ci-shared\n- own/dep\n# shared:endif\n- __go_module__\n' |
    t_shared .golangci.yml
}

test_writes_each_copy_rendered_and_check_agrees() {
  fixture
  t_run "$SCRIPTS/own_files.sh"
  t_rc 0
  t_file "$T/tree/.github/workflows/codeql.yml" $'name: CodeQL\nlang: go\nactions: true'
  t_file "$T/tree/.github/workflows/link-check.yml" 'name: Link check'
  t_file "$T/tree/.github/workflows/scorecard.yml" 'name: Scorecard'
  t_file "$T/tree/.github/workflows/tool-versions.yml" $'name: Tool versions\nhint: own'
  t_file "$T/tree/.github/dependabot.yml" $'version: 2\nown: true'
  t_file "$T/tree/.gitignore" $'local/\n/.vscode'
  t_file "$T/tree/.gitleaks.toml" '[extend]'
  t_file "$T/tree/REUSE.toml" 'version = 1'
  t_file "$T/tree/.golangci.yml" $'allow:\n- own/dep\n- ci-shared/scripts'
  t_run "$SCRIPTS/own_files.sh" --check
  t_rc 0
}

test_check_names_each_stale_copy() {
  fixture
  "$SCRIPTS/own_files.sh"
  echo 'name: Scorecard v2' | t_shared .github/workflows/scorecard.yml
  rm "$T/tree/.github/workflows/codeql.yml"
  printf 'version: 2\n# shared:if repo=ci-shared\nown: false\n# shared:endif\n' | t_shared .github/dependabot.yml
  t_run "$SCRIPTS/own_files.sh" --check
  t_rc 3
  t_out ".github/workflows/codeql.yml is out of date: run scripts/own_files.sh" \
    ".github/workflows/scorecard.yml is out of date" ".github/dependabot.yml is out of date"
  t_no_out "link-check.yml"
}

test_failed_render_leaves_the_copy() {
  fixture
  "$SCRIPTS/own_files.sh"
  rm "$T/tree/files/.github/workflows/codeql.yml"
  t_run "$SCRIPTS/own_files.sh"
  [ "$T_RC" != 0 ] || t_fail "exit 0, wanted the render's failure"
  t_file "$T/tree/.github/workflows/codeql.yml" $'name: CodeQL\nlang: go\nactions: true'
}

t_main
