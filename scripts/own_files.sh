#!/usr/bin/env bash
# Writes this repository's own copies of the shared files it uses as a target
# would: the workflows it runs, rendered with no values, as for a repository no
# target names, but codeql.yml, which takes `language=go` for the module in
# scripts/; tool-versions.yml, dependabot.yml, .gitignore, .gitleaks.toml and
# REUSE.toml, rendered for `repo=ci-shared`; and .golangci.yml, for
# `repo=ci-shared` with the module's path. They are copies, not symlinks into
# files/ like the lint configs and actions: a template's markers must not
# reach them, Actions does not run a symlinked workflow, and git does not
# follow a symlinked .gitignore.
#
#   scripts/own_files.sh [--check]
#
# A copy is written only once its render succeeds, so a render that fails
# leaves it as it was. --check writes nothing and fails, naming each, when a
# copy is out of date.
set -euo pipefail

# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
ci_tmpdir

# each path, then the key=value pairs it is rendered with
OWN=(
  ".github/workflows/codeql.yml language=go"
  .github/workflows/link-check.yml
  .github/workflows/scorecard.yml
  ".github/workflows/tool-versions.yml repo=ci-shared"
  ".github/dependabot.yml repo=ci-shared"
  ".gitignore repo=ci-shared"
  ".gitleaks.toml repo=ci-shared"
  "REUSE.toml repo=ci-shared"
  ".golangci.yml repo=ci-shared go_module=ci-shared/scripts"
)

stale=0
for row in "${OWN[@]}"; do
  read -r path vars <<<"$row"
  if [ "${1:-}" = --check ]; then
    # shellcheck disable=SC2086 # $vars is key=value words, split on purpose
    if ! ci_render "$path" $vars | cmp -s - "$CI_SHARED_DIR/$path"; then
      echo "$path is out of date: run scripts/own_files.sh" >&2
      stale=$((stale + 1))
    fi
  else
    # shellcheck disable=SC2086 # as above
    ci_render "$path" $vars >"$CI_TMP/own"
    cat "$CI_TMP/own" >"$CI_SHARED_DIR/$path"
  fi
done
exit "$stale"
