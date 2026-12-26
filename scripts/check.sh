#!/usr/bin/env bash
# Runs the checks this repository ships over the repository itself, files/
# included, with the shared configs, then each template as every target receives
# it: the `run` lines below are the list. CI's checks workflow runs the same
# script.
#
#   scripts/check.sh           every check
#   scripts/check.sh --fast    the linters and formatters alone, each over the
#                              files it reads among those changed since the
#                              last push, and not at all where it reads none
#
# Changed: against the branch's upstream (HEAD where it has none, every file
# before a first commit), with what is uncommitted or untracked. --fast leaves
# out what needs the pins, the network or the history, and the generated
# files' and templates' checks; its zizmor runs offline.
#
# Needs the lock's tools on PATH (`mise install` here, then `mise bin-paths`
# or `mise activate`), requirements-dev.txt's tools, and
# `npm ci --prefix .github` once. A
# missing tool fails its check rather than skipping it. Exits with the number
# of checks that failed.
# +e: every check runs, even under an errexit an exported SHELLOPTS hands in
set +e -uo pipefail

# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"
cd "$CI_SHARED_DIR" || exit 1
ci_tmpdir

fast=0
case ${1:-} in
--fast) fast=1 ;;
"") ;;
*)
  echo "usage: check.sh [--fast]" >&2
  exit 2
  ;;
esac
changed=""
if [ "$fast" = 1 ]; then
  if ! git rev-parse -q --verify HEAD >/dev/null 2>&1; then
    changed="$(git ls-files --cached --others --exclude-standard)"
  else
    base=HEAD
    if git rev-parse -q --verify '@{upstream}' >/dev/null 2>&1; then
      base="$(git merge-base HEAD '@{upstream}')"
    fi
    changed="$(git diff --name-only --diff-filter=d "$base" -- && git ls-files --others --exclude-standard)"
  fi
fi
# keep FILE... - prints each FILE a check is to read: every one, or under
# --fast those changed
keep() {
  local f
  for f; do
    if [ "$fast" = 0 ] || grep -qxF -- "$f" <<<"$changed"; then echo "$f"; fi
  done
}

failed=0
run() {
  local name=$1
  shift
  echo "== $name"
  if "$@"; then
    echo "ok"
  else
    echo "::error title=$name::$name failed"
    failed=$((failed + 1))
  fi
}
# over COUNT NAME COMMAND... - `run NAME COMMAND...`, unless --fast left it
# none of the COUNT files it reads
over() {
  local count=$1
  shift
  if [ "$fast" = 0 ] || [ "$count" -gt 0 ]; then run "$@"; fi
}

scripts=()
while IFS= read -r f; do scripts+=("$f"); done < <(
  find scripts tests .github/scripts files -name '*.sh' -type f | LC_ALL=C sort
)
# shipped bash with no .sh name
if [ -f files/.claude/plan-scan ]; then scripts+=(files/.claude/plan-scan); fi
mapfile -t scripts < <(keep "${scripts[@]}")
go=()
while IFS= read -r f; do go+=("$f"); done < <(
  find scripts \( -name '*.go' -o -name go.mod -o -name go.sum \) -type f | LC_ALL=C sort
)
mapfile -t go < <(keep ${go[@]+"${go[@]}"})
mapfile -t workflows < <(keep .github/workflows/*.yml files/.github/workflows/*.yml)
mapfile -t actions < <(keep files/.github/actions/*/action.yml)
# what constricter reads, then prettier and typos, then markdownlint
python=(scripts tests) any=(.) md=('**/*.md') unknown=() typos=()
if [ "$fast" = 1 ]; then
  mapfile -t python < <(keep scripts/*.py tests/*.py)
  any=() md=()
  # not a link: prettier refuses one it is handed, and its target is listed
  # when that changed
  while IFS= read -r f; do
    if [ ! -f "$f" ] || [ -L "$f" ]; then continue; fi
    any+=("$f")
    case $f in *.md) md+=("$f") ;; esac
  done <<<"$changed"
  # a file prettier has no parser for, and a list that holds raw templates
  # alone
  unknown=(--ignore-unknown --no-error-on-unmatched-pattern)
  # typos reads a hidden file or folder only when handed it, which a run over
  # the tree never does
  for f in ${any[@]+"${any[@]}"}; do
    case /$f in */.*) ;; *) typos+=("$f") ;; esac
  done
  # the README's venv, for a shell that has not activated it
  if [ -d local/venv/bin ]; then PATH="$CI_SHARED_DIR/local/venv/bin:$PATH"; fi
fi
bin=.github/node_modules/.bin

# The tools checks.yml installs must be the lock's on PATH too: a local run on
# another version can pass where CI fails, or the reverse. mise names the
# binary the lock gives each, from .config/mise/ (links into files/), and
# PATH's must be that one.
# shellcheck disable=SC2329 # run calls it by name
pins() {
  local ok=0 tool want have tools=()
  read -ra tools <<<"$(sed -n 's/^ *tools: //p' .github/workflows/checks.yml)"
  for tool in "${tools[@]}"; do
    # stdout alone: a global config's warnings go to stderr
    if ! want="$(mise which "$tool" 2>"$CI_TMP/which.err")"; then
      echo "$tool: mise has no install of the lock's version: $(tail -n 1 "$CI_TMP/which.err")"
      ok=1
      continue
    fi
    have="$(command -v "$tool" || true)"
    [ "$have" = "$want" ] || {
      echo "$tool on PATH is ${have:-missing}, not the lock's $want"
      ok=1
    }
  done
  return "$ok"
}
if [ "$fast" = 0 ]; then run pins pins; fi
# zizmor reads GH_TOKEN itself for its online audits, and refuses an empty
# one, so an empty token is unset rather than left for it to find
offline=()
if [ -z "${GH_TOKEN:-}" ] || [ "$fast" = 1 ]; then
  unset GH_TOKEN
  offline=(--offline)
fi

# A template workflow's blocks can hold a value a target chooses (an egress
# policy), so lint_workflows.sh reads it rendered below, not raw
raw_lint_workflows=()
for f in ${workflows[@]+"${workflows[@]}"}; do
  case $f in files/*) ! ci_is_template "${f#files/}" || continue ;; esac
  raw_lint_workflows+=("$f")
done
over ${#scripts[@]} shellcheck shellcheck -x ${scripts[@]+"${scripts[@]}"}
over ${#scripts[@]} shfmt shfmt -d ${scripts[@]+"${scripts[@]}"}
# the whole module, whichever of its files changed, formatters included
# shellcheck disable=SC2329 # run calls it by name
golangci() { (cd scripts && golangci-lint run --config ../.golangci.yml ./...); }
over ${#go[@]} golangci golangci
over ${#python[@]} constricter constricter ${python[@]+"${python[@]}"}
over ${#workflows[@]} actionlint actionlint ${workflows[@]+"${workflows[@]}"}
over $((${#raw_lint_workflows[@]} + ${#actions[@]})) lint-workflows .github/scripts/lint_workflows.sh \
  ${raw_lint_workflows[@]+"${raw_lint_workflows[@]}"} ${actions[@]+"${actions[@]}"}
over $((${#workflows[@]} + ${#actions[@]})) zizmor zizmor --config .github/zizmor.yml ${offline[@]+"${offline[@]}"} .github/workflows files/.github
# A Markdown template's markers break the lists around them, and a JSON
# template's are not JSON, so the raw copies are formatted rendered below
# instead. .claude/ and local/ are untracked (agent state, which a session may
# mount as unreadable devices, and this machine's output), as lychee.toml
# excludes them too.
raw_prettier=(${any[@]+"${any[@]}"}) raw_markdownlint=(${md[@]+"${md[@]}"} '#**/node_modules' '#.claude' '#local')
while IFS= read -r f; do
  ci_is_template "${f#files/}" || continue
  raw_prettier+=("!$f")
  case $f in *.md) raw_markdownlint+=("#$f") ;; esac
done < <(find files \( -name '*.md' -o -name '*.json' \) -type f | LC_ALL=C sort)
over ${#any[@]} prettier "$bin/prettier" --check ${unknown[@]+"${unknown[@]}"} "${raw_prettier[@]}"
over ${#md[@]} markdownlint "$bin/markdownlint-cli2" "${raw_markdownlint[@]}"
# lychee offline, as each target's CI runs it: a relative link or an anchor
# that no longer resolves. link-check.yml sweeps the external links weekly.
# shellcheck disable=SC2329 # run calls it by name
links() {
  local f
  git ls-files '*.md' | while IFS= read -r f; do keep "$f"; done |
    xargs -r -d '\n' lychee --config lychee.toml --offline --include-fragments --no-progress
}
run lychee links
over ${#typos[@]} typos typos ${typos[@]+"${typos[@]}"}
# what is left needs the pins' versions, the network or the history, or reads
# the generated files and the templates
if [ "$fast" = 1 ]; then exit "$failed"; fi
run gitleaks gitleaks git --redact --no-banner .
run reuse reuse --no-multiprocessing lint

# The locks, as advisories.yml reads them: npm audit exits non-zero on a
# finding and on a failure alike, and its JSON carries a count only when the
# audit ran.
# shellcheck source=../files/.github/scripts/lib.sh
source "$CI_SCRIPTS_DIR/../files/.github/scripts/lib.sh"
# shellcheck disable=SC2329 # run calls it by name
audit() {
  local ok=0 report open
  pip-audit --strict --require-hashes --disable-pip -r requirements-dev.txt || ok=1
  report="$CI_TMP/npm-audit.json"
  npm audit --prefix .github --json >"$report" 2>&1 || true
  if ! jq -e '.metadata.vulnerabilities.total' "$report" >/dev/null 2>&1; then
    cat "$report"
    echo "npm audit did not run"
    ok=1
  else
    open="$(_ci_npm_audit_reported "$report" |
      grep -vxFf <(_ci_npm_audit_accepted files/.github/osv-scanner.toml) || true)"
    [ -z "$open" ] || {
      echo "npm audit reports advisories files/.github/osv-scanner.toml does not accept:"
      echo "$open"
      ok=1
    }
  fi
  return "$ok"
}
run audit audit
run usage "$CI_SCRIPTS_DIR/usage.sh" --check
run own-files "$CI_SCRIPTS_DIR/own_files.sh" --check
run mise-lock "$CI_SCRIPTS_DIR/mise_lock.sh" --check

# Each template rendered for every target that receives it, so a placeholder or
# block that breaks only one repository's copy still fails here.
run config ci_load
rows="$(ci_rows)"

# Every target has a mint step in sync.yml: one missing otherwise only shows
# when a run skips the target.
# shellcheck disable=SC2329 # run calls it by name
mint() {
  local ok=0 name
  while read -r name; do
    if ! grep -qE "^ +- id: app-$name\$" .github/workflows/sync.yml ||
      ! grep -qE "^ +TARGET: $name\$" .github/workflows/sync.yml; then
      echo "$name has no mint step in .github/workflows/sync.yml"
      ok=1
    fi
  done < <(ci_configs | jq -r '.[].name')
  return "$ok"
}
run mint mint

# files/.gitignore is the template with every target's block active, so git
# applies a target's blanket rule (*.toml, *.txt) to files/ here, and a new
# shared file it matches never reaches a commit unless the template negates
# it. Tracked files are past the rules, so this catches the one not yet added.
# shellcheck disable=SC2329 # run calls it by name
ignored() {
  local found=0 path
  while read -r path; do
    git check-ignore -q -- "files/$path" || continue
    echo "files/$path is ignored by files/.gitignore: negate the rule in the template"
    found=1
  done < <(cut -d' ' -f2 <<<"$rows" | LC_ALL=C sort -u)
  [ "$found" = 0 ]
}
run ignored ignored
rendered="$CI_TMP/render"
templates=() workflows_rendered=() md_rendered=()
declare -A keys=()
# shellcheck disable=SC2086 # $vars is key=value words, split on purpose
while read -r name path vars; do
  # a template's row carries at least repo=<name>
  [ -n "$vars" ] || continue
  mkdir -p "$rendered/$name/$(dirname "$path")"
  ci_render "$path" $vars >"$rendered/$name/$path"
  templates+=("$rendered/$name/$path")
  case "$path" in
  .github/workflows/*) workflows_rendered+=("$rendered/$name/$path") ;;
  *.md) md_rendered+=("$rendered/$name/$path") ;;
  esac
  for kv in $vars; do
    case " ${keys[$path]:-} " in
    *" ${kv%%=*} "*) ;;
    *) keys[$path]="${keys[$path]:-} ${kv%%=*}" ;;
    esac
  done
done <<<"$rows"

# No file a target receives names this repository: a target says "the shared
# files" or "the shared-file sync". A template is read as each target gets it,
# so a `shared:if repo=ci-shared` block, which no target keeps, may name it.
# shellcheck disable=SC2329 # run calls it by name
unnamed() {
  local name path vars f hits found=0
  local -A seen=()
  while read -r name path vars; do
    [ -n "$path" ] || continue
    if [ -n "$vars" ]; then
      f="$rendered/$name/$path"
    else
      f="files/$path"
    fi
    [ -z "${seen[$f]:-}" ] || continue
    seen[$f]=1
    if hits="$(grep -niwIF ci-shared "$f")"; then
      printf '%s names ci-shared:\n%s\n' "${f#"$rendered"/}" "$hits"
      found=1
    fi
  done <<<"$rows"
  [ "$found" = 0 ]
}
run unnamed unnamed

# A `__key__` still in a rendering, for a key any target gives that path: a
# value a target forgot, or one used only inside a block another target keeps.
# shellcheck disable=SC2329 # run calls it by name
unrendered() {
  local f path key found=0
  for f in "${templates[@]}"; do
    path="${f#"$rendered"/*/}"
    for key in ${keys[$path]:-}; do
      if grep -qF "__${key}__" "$f"; then
        echo "${f#"$rendered"/} leaves __${key}__ unrendered"
        found=1
      fi
    done
  done
  [ "$found" = 0 ]
}

if [ ${#templates[@]} -gt 0 ]; then
  run unrendered unrendered
  # --ignore-unknown: a file prettier has no parser for (.gitattributes)
  run prettier-rendered "$bin/prettier" --check --config .prettierrc.yaml --ignore-unknown "${templates[@]}"
fi
if [ ${#workflows_rendered[@]} -gt 0 ]; then
  # named: a rendering sits outside this tree, where actionlint would not find
  # the runner labels it is told of
  run actionlint-rendered actionlint -config-file .github/actionlint.yaml "${workflows_rendered[@]}"
  run lint-workflows-rendered .github/scripts/lint_workflows.sh "${workflows_rendered[@]}"
fi
if [ ${#md_rendered[@]} -gt 0 ]; then
  run markdownlint-rendered "$bin/markdownlint-cli2" --config .markdownlint.yaml "${md_rendered[@]}"
fi

exit "$failed"
