#!/usr/bin/env bash
# scripts/check.sh over a fixture tree with every tool faked: each check runs
# on the right paths, a failure is counted and annotated, each template is
# linted as every target receives it, and --fast runs the linters alone over
# the changed files.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# A fake tool logging "<name> <args>" to $T/tools.log, copying any rendered
# template it is handed to $T/rendered.log, and failing when FAIL names it.
tool() {
  t_fake "$1" <<'EOF'
#!/usr/bin/env bash
name="$(basename "$0")"
echo "$name $*" >>"$T/tools.log"
for f; do
  case $f in */ci-tmp.??????/render/*) { echo "== ${f#*/ci-tmp.??????/render/}" && cat "$f"; } >>"$T/rendered.log" ;; esac
done
case " ${FAIL:-} " in *" $name "*) exit 1 ;; esac
exit 0
EOF
}

# A fake `mise which <tool>`: the fake on PATH, or elsewhere when STALE names
# the tool, or no install when MISSING does; a warning on stderr every time,
# as a global config's unlocked tools give
mise_fake() {
  t_fake mise <<'EOF'
#!/usr/bin/env bash
[ "$1" = which ] || exit 3
echo "mise WARN  a global tool is not in the lockfile" >&2
case " ${MISSING:-} " in *" $2 "*) echo "$2 is not installed" >&2 && exit 1 ;; esac
case " ${STALE:-} " in *" $2 "*) echo "/elsewhere/$2" && exit 0 ;; esac
echo "$T/bin/$2"
EOF
}

# A fake npm whose audit answers $T/npm-audit.json, exiting 1 as npm does on a
# finding, else a clean report; FAIL names it to fail before any report.
npm_fake() {
  t_fake npm <<'EOF'
#!/usr/bin/env bash
echo "npm $*" >>"$T/tools.log"
case " ${FAIL:-} " in *" npm "*) echo "npm ERR! registry unreachable" >&2 && exit 1 ;; esac
cat "$T/npm-audit.json" 2>/dev/null || echo '{"metadata":{"vulnerabilities":{"total":0}},"vulnerabilities":{}}'
[ ! -e "$T/npm-audit.json" ]
EOF
}

# Target a receives a template workflow (values and a block), a plain
# workflow and a non-workflow file; target b receives the template alone. The
# tree keeps its own copies of codeql.yml, link-check.yml, scorecard.yml,
# tool-versions.yml, dependabot.yml, .gitignore and REUSE.toml.
t_once() {
  local t
  for t in shellcheck shfmt golangci-lint constricter actionlint zizmor lychee typos gitleaks reuse pip-audit; do tool "$t"; done
  npm_fake
  mise_fake
  mkdir -p "$T/tree/scripts" "$T/tree/tests" "$T/tree/.github/scripts" \
    "$T/tree/.github/workflows" "$T/tree/.github/node_modules/.bin"
  echo 'true' >"$T/tree/scripts/s.sh"
  echo 'true' >"$T/tree/tests/t_test.sh"
  echo 'on: push' >"$T/tree/.github/workflows/own.yml"
  printf 'on: push\n# the setup-tools step\n          tools: shellcheck gitleaks\n' >"$T/tree/.github/workflows/checks.yml"
  cat >"$T/tree/.github/workflows/sync.yml" <<'EOF'
on: push
      - id: app-a
          TARGET: a
      - id: app-b
          TARGET: b
EOF
  echo '{}' >"$T/tree/.github/zizmor.yml"
  : >"$T/tree/requirements-dev.txt"
  printf '[[IgnoredVulns]]\nid = "GHSA-vfj7-8cjw-p6xm"\n' | t_shared .github/osv-scanner.toml
  ln -s ../../../bin/actionlint "$T/tree/.github/scripts/lint_workflows.sh"
  ln -s ../../../../bin/actionlint "$T/tree/.github/node_modules/.bin/prettier"
  ln -s ../../../../bin/actionlint "$T/tree/.github/node_modules/.bin/markdownlint-cli2"
  t_own_sources
  printf 'name: __Language__\n# shared:if language\nlang: __language__\n# shared:endif\n' |
    t_shared .github/workflows/codeql.yml
  printf '# shared:unless language\nactions-only: true\n# shared:endif\n' |
    t_shared .github/workflows/marked.yml
  echo 'on: push' | t_shared .github/workflows/plain.yml
  echo 'x' | t_shared .github/actions/a/action.yml
  echo 'true' | t_shared .github/scripts/shared.sh
  t_target a dev .github/workflows/codeql.yml .github/workflows/plain.yml .github/actions/a/action.yml
  t_toml a <<'EOF'
[templates.".github/workflows/codeql.yml"]
language = "rust"
Language = "Rust"
EOF
  t_target b dev .github/workflows/marked.yml
  "$SCRIPTS/usage.sh"
  "$SCRIPTS/own_files.sh"
  t_git "$T/tree" init -q
}

test_runs_every_check_over_the_tree() {
  # lychee reads the tracked Markdown alone
  echo '# t' >"$T/tree/README.md"
  echo '# u' >"$T/tree/untracked.md"
  t_git "$T/tree" add README.md
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  t_out "== pins" "== shellcheck" "== markdownlint" "== lychee" "== typos" "== gitleaks" "== reuse" "== audit" "== usage" "== own-files" \
    "== config" "== mint" "== unnamed" "== lint-workflows-rendered"
  t_no_out "::error"
  t_in -x "$T/tools.log" 'shellcheck -x files/.github/scripts/shared.sh scripts/s.sh tests/t_test.sh' \
    'constricter scripts tests' 'golangci-lint run --config ../.golangci.yml ./...' \
    'lychee --config lychee.toml --offline --include-fragments --no-progress README.md' \
    'typos ' 'gitleaks git --redact --no-banner .' 'reuse --no-multiprocessing lint' \
    'pip-audit --strict --require-hashes --disable-pip -r requirements-dev.txt' 'npm audit --prefix .github --json' \
    'zizmor --config .github/zizmor.yml --offline .github/workflows files/.github' \
    'prettier --check .' \
    'lint_workflows.sh .github/workflows/checks.yml .github/workflows/codeql.yml .github/workflows/link-check.yml .github/workflows/own.yml .github/workflows/scorecard.yml .github/workflows/sync.yml .github/workflows/tool-versions.yml files/.github/workflows/link-check.yml files/.github/workflows/plain.yml files/.github/workflows/scorecard.yml files/.github/workflows/tool-versions.yml files/.github/actions/a/action.yml'
  # the renderings read the shared runner labels and prettier config
  t_match "$T/tools.log" '^actionlint -config-file .github/actionlint.yaml .*/ci-tmp\.[^/]*/render/' \
    '^prettier --check --config .prettierrc.yaml .*/ci-tmp\.[^/]*/render/'
  # prettier, actionlint and lint_workflows.sh each see every rendering
  t_file "$T/rendered.log" "$(
    for _ in 1 2 3; do
      cat <<'EOF'
== a/.github/workflows/codeql.yml
name: Rust
lang: rust
== b/.github/workflows/marked.yml
actions-only: true
EOF
    done
  )"
}

test_lints_the_shipped_plan_scan() {
  echo 'true' | t_shared .claude/plan-scan x
  "$SCRIPTS/usage.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  t_in -x "$T/tools.log" \
    'shellcheck -x files/.github/scripts/shared.sh scripts/s.sh tests/t_test.sh files/.claude/plan-scan' \
    'shfmt -d files/.github/scripts/shared.sh scripts/s.sh tests/t_test.sh files/.claude/plan-scan'
}

test_lints_a_markdown_template_rendered_not_raw() {
  printf '# __repo__\n\n<!-- shared:if repo=a -->\n- only a\n<!-- shared:endif -->\n' | t_shared docs/t.md
  printf '# shared:if repo=a\n*.apk binary\n# shared:endif\n' | t_shared .gitattributes
  t_target a dev .github/workflows/plain.yml docs/t.md .gitattributes
  t_target b dev docs/t.md
  "$SCRIPTS/usage.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  t_out "== markdownlint-rendered"
  t_no_out "actionlint-rendered"
  # the raw template is kept from prettier and markdownlint
  t_in -x "$T/tools.log" 'prettier --check . !files/docs/t.md' 'markdownlint-cli2 **/*.md #**/node_modules #.claude #local #files/docs/t.md'
  t_match "$T/tools.log" '^markdownlint-cli2 --config .markdownlint.yaml .*/a/docs/t.md .*/b/docs/t.md$'
  # every rendering, a file prettier has no parser for included: --ignore-unknown skips it
  t_match "$T/tools.log" '^prettier --check --config .prettierrc.yaml --ignore-unknown .*/a/.gitattributes .*/a/docs/t.md .*/b/docs/t.md$'
  # prettier sees every rendering (a's .gitattributes keeps its block on the
  # implicit repo alone), markdownlint the Markdown alone
  t_file "$T/rendered.log" - <<'EOF'
== a/.gitattributes
*.apk binary
== a/docs/t.md
# a

- only a
== b/docs/t.md
# b

== a/docs/t.md
# a

- only a
== b/docs/t.md
# b

EOF
}

test_lints_a_json_template_rendered_not_raw() {
  printf '{\n# shared:if repo=a\n  "a": true,\n# shared:endif\n  "b": true\n}\n' | t_shared .vscode/settings.json
  t_target a dev .github/workflows/plain.yml .vscode/settings.json
  t_target b dev .vscode/settings.json
  "$SCRIPTS/usage.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  # the raw template is kept from prettier; markdownlint's raw list is unchanged
  t_in -x "$T/tools.log" 'prettier --check . !files/.vscode/settings.json' 'markdownlint-cli2 **/*.md #**/node_modules #.claude #local'
  t_match "$T/tools.log" '^prettier --check --config .prettierrc.yaml --ignore-unknown .*/a/.vscode/settings.json .*/b/.vscode/settings.json$'
  t_file "$T/rendered.log" - <<'EOF'
== a/.vscode/settings.json
{
  "a": true,
  "b": true
}
== b/.vscode/settings.json
{
  "b": true
}
EOF
}

test_a_value_a_target_lacks_fails() {
  printf 'name: __tool__\n# shared:if tool\nrun: __tool__\n# shared:endif\n' | t_shared .github/workflows/u.yml
  t_target a dev .github/workflows/u.yml
  t_toml a <<'EOF'
[templates.".github/workflows/u.yml"]
tool = "t"
EOF
  t_target b dev .github/workflows/u.yml
  "$SCRIPTS/usage.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out "b/.github/workflows/u.yml leaves __tool__ unrendered" "::error title=unrendered::unrendered failed"
  t_no_out "a/.github/workflows/u.yml leaves"
}

test_a_received_file_naming_this_repo_fails() {
  # a plain file, read once though two targets receive it
  printf 'on: push\n# CI-Shared bumps it\n' | t_shared .github/workflows/plain.yml
  # a template: a's rendering keeps the naming block, b's drops it; the
  # repo=ci-shared block no target keeps; and a word that only contains the name
  printf '# shared:if repo=a\n# from ci-shared'"'"'s lock\n# shared:endif\n# shared:if repo=ci-shared\n# ci-shared alone\n# shared:endif\n# xci-sharedx\n' |
    t_shared .github/workflows/marked.yml
  t_target a dev .github/workflows/plain.yml .github/workflows/marked.yml
  t_target b dev .github/workflows/plain.yml .github/workflows/marked.yml
  "$SCRIPTS/usage.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out "files/.github/workflows/plain.yml names ci-shared:" "2:# CI-Shared bumps it" \
    "a/.github/workflows/marked.yml names ci-shared:" "1:# from ci-shared's lock" \
    "::error title=unnamed::unnamed failed"
  t_no_out "b/.github/workflows/marked.yml names" "ci-shared alone" "xci-sharedx"
  t_eq "$(grep -c 'plain.yml names ci-shared' "$T/out")" 1 "plain.yml's reports"
}

test_counts_and_annotates_each_failure() {
  t_run env FAIL="shellcheck zizmor pip-audit" GH_TOKEN=t "$SCRIPTS/check.sh"
  t_rc 3
  t_out "::error title=shellcheck::shellcheck failed" "::error title=zizmor::zizmor failed" \
    "::error title=audit::audit failed"
  # online, with a token
  t_in -x "$T/tools.log" 'zizmor --config .github/zizmor.yml .github/workflows files/.github'
}

test_a_target_without_a_mint_step_fails() {
  sed -i -e '/TARGET: b/d' "$T/tree/.github/workflows/sync.yml"
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out "b has no mint step in .github/workflows/sync.yml" "::error title=mint::mint failed"
  t_no_out "a has no mint step"
  printf '      - id: app-b\n          TARGET: a\n          TARGET: b\n' >"$T/tree/.github/workflows/sync.yml"
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out "a has no mint step in .github/workflows/sync.yml"
}

test_a_tool_off_the_lock_fails() {
  t_run env STALE=gitleaks "$SCRIPTS/check.sh"
  t_rc 1
  t_out "gitleaks on PATH is $T/bin/gitleaks, not the lock's /elsewhere/gitleaks" "::error title=pins::pins failed"
  t_no_out "shellcheck on PATH"
}

test_a_tool_missing_or_not_installed_fails() {
  printf 'on: push\n          tools: shellcheck nosuchtool typos\n' >"$T/tree/.github/workflows/checks.yml"
  t_run env MISSING=typos "$SCRIPTS/check.sh"
  t_rc 1
  t_out "nosuchtool on PATH is missing, not the lock's $T/bin/nosuchtool" \
    "typos: mise has no install of the lock's version: typos is not installed" "::error title=pins::pins failed"
}

test_a_shared_file_the_template_gitignore_swallows_fails() {
  # a target's blanket rule in the shared .gitignore applies to files/ here
  printf '# shared:if repo=a\n*.toml\n# shared:endif\n' | t_shared .gitignore
  echo 'x = 1' | t_shared tool.toml
  echo 'x = 1' | t_shared .github/kept.toml
  t_target b dev tool.toml .github/kept.toml
  "$SCRIPTS/usage.sh"
  "$SCRIPTS/own_files.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out "files/tool.toml is ignored by files/.gitignore: negate the rule in the template" \
    "files/.github/kept.toml is ignored" "::error title=ignored::ignored failed"
  # negated in the template, the file reaches a commit again; one already
  # tracked is past the rules
  printf '# shared:if repo=a\n*.toml\n!tool.toml\n# shared:endif\n' | t_shared .gitignore
  "$SCRIPTS/own_files.sh"
  t_git "$T/tree" add -f files/.github/kept.toml
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  t_no_out "is ignored"
}

test_an_npm_advisory_fails_unless_accepted() {
  # one accepted id and one not, the second reached through a dependency name
  # as well as its url
  cat >"$T/npm-audit.json" <<'EOF'
{"metadata":{"vulnerabilities":{"total":2}},"vulnerabilities":{
  "braces":{"via":[{"url":"https://github.com/advisories/GHSA-vfj7-8cjw-p6xm"}]},
  "micromatch":{"via":["braces",{"url":"https://github.com/advisories/GHSA-0000-open-0000"}]}}}
EOF
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out "npm audit reports advisories files/.github/osv-scanner.toml does not accept:" "GHSA-0000-open-0000" \
    "::error title=audit::audit failed"
  t_no_out "GHSA-vfj7-8cjw-p6xm"
}

test_an_accepted_npm_advisory_alone_passes() {
  cat >"$T/npm-audit.json" <<'EOF'
{"metadata":{"vulnerabilities":{"total":1}},"vulnerabilities":{
  "braces":{"via":[{"url":"https://github.com/advisories/GHSA-vfj7-8cjw-p6xm"}]}}}
EOF
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  t_no_out "npm audit reports"
}

test_an_npm_audit_that_did_not_run_fails() {
  t_run env FAIL=npm "$SCRIPTS/check.sh"
  t_rc 1
  t_out "npm ERR! registry unreachable" "npm audit did not run" "::error title=audit::audit failed"
}

test_an_empty_token_is_unset_for_zizmor() {
  # zizmor reads GH_TOKEN itself and refuses an empty one
  t_fake zizmor <<'EOF'
#!/usr/bin/env bash
[ -z "${GH_TOKEN+set}" ] || { echo "GH_TOKEN is set to '$GH_TOKEN'"; exit 1; }
echo "zizmor $*" >>"$T/tools.log"
EOF
  t_run env GH_TOKEN= "$SCRIPTS/check.sh"
  t_rc 0
  t_in -x "$T/tools.log" 'zizmor --config .github/zizmor.yml --offline .github/workflows files/.github'
}

test_a_stale_own_file_fails() {
  echo 'on: pull_request' | t_shared .github/workflows/scorecard.yml
  t_run "$SCRIPTS/check.sh"
  t_rc 1
  t_out ".github/workflows/scorecard.yml is out of date" "::error title=own-files::own-files failed"
}

test_an_invalid_config_fails_and_renders_nothing() {
  t_target c dev missing.yml
  t_run "$SCRIPTS/check.sh"
  t_rc 2
  t_out "::error title=usage::usage failed" \
    "::error title=config::config failed" "ci_load has not run"
  t_no_out "rendered"
}

test_no_templates_no_rendered_checks() {
  t_target a dev .github/workflows/plain.yml
  rm "$T/tree/repos/b.toml"
  "$SCRIPTS/usage.sh"
  t_run "$SCRIPTS/check.sh"
  t_rc 0
  t_no_out "rendered"
}

test_fast_reads_every_file_before_a_first_commit() {
  echo '# t' >"$T/tree/README.md"
  echo 'x = 1' >"$T/tree/scripts/p.py"
  echo 'module x' >"$T/tree/scripts/go.mod"
  t_git "$T/tree" add README.md
  t_run "$SCRIPTS/check.sh" --fast
  t_rc 0
  t_out "== shellcheck" "== shfmt" "== golangci" "== constricter" "== actionlint" "== lint-workflows" "== zizmor" \
    "== prettier" "== markdownlint" "== lychee" "== typos"
  # nothing that needs the pins, the network or the history, or reads the
  # generated files and the templates
  t_no_out "::error" "== pins" "== gitleaks" "== reuse" "== audit" "== usage" "== own-files" "== config" "rendered"
  t_in -x "$T/tools.log" 'shellcheck -x files/.github/scripts/shared.sh scripts/s.sh tests/t_test.sh' \
    'constricter scripts/p.py' \
    'zizmor --config .github/zizmor.yml --offline .github/workflows files/.github' \
    'lychee --config lychee.toml --offline --include-fragments --no-progress README.md'
  t_match "$T/tools.log" '^actionlint \.github/workflows/checks\.yml .* files/\.github/workflows/plain\.yml' \
    '^lint_workflows\.sh \.github/workflows/checks\.yml .* files/\.github/actions/a/action\.yml$' \
    '^prettier --check --ignore-unknown --no-error-on-unmatched-pattern .*README\.md' \
    '^markdownlint-cli2 .*README\.md .*#local$' \
    '^typos .*README\.md'
  # no link reaches prettier, and no hidden path typos
  t_not_in "$T/tools.log" ' .github/scripts/lint_workflows.sh'
  # not a pipe: under pipefail a `grep -q` that stops early can fail its writer
  if grep -qE '( |/)\.' < <(grep '^typos ' "$T/tools.log"); then t_fail "typos was handed a hidden path"; fi
}

test_fast_reads_the_changed_files_alone() {
  t_git "$T/tree" add -A
  t_git "$T/tree" commit -q -m fixture
  : >"$T/tools.log"
  t_run "$SCRIPTS/check.sh" --fast
  t_rc 0
  # nothing changed, so no tool runs
  t_no_out "== shellcheck" "== golangci" "== prettier" "== typos"
  t_file "$T/tools.log" ""
  echo 'false' >"$T/tree/scripts/s.sh"
  echo '# new' >"$T/tree/NEW.md"
  t_run "$SCRIPTS/check.sh" --fast
  t_rc 0
  t_file "$T/tools.log" - <<'EOF'
shellcheck -x scripts/s.sh
shfmt -d scripts/s.sh
prettier --check --ignore-unknown --no-error-on-unmatched-pattern scripts/s.sh NEW.md
markdownlint-cli2 NEW.md #**/node_modules #.claude #local
typos scripts/s.sh NEW.md
EOF
}

test_fast_counts_from_the_upstream_branch() {
  t_git "$T/tree" add -A
  t_git "$T/tree" commit -q -m fixture
  t_git "$T/tree" branch pushed
  t_git "$T/tree" branch -q --set-upstream-to=pushed
  echo 'false' >"$T/tree/scripts/s.sh"
  t_git "$T/tree" commit -q -a -m unpushed
  t_run "$SCRIPTS/check.sh" --fast
  t_rc 0
  t_in -x "$T/tools.log" 'shellcheck -x scripts/s.sh' 'typos scripts/s.sh'
}

test_fast_keeps_zizmor_offline_and_finds_the_venv() {
  mkdir -p "$T/tree/local/venv/bin"
  cat >"$T/tree/local/venv/bin/constricter" <<'EOF'
#!/usr/bin/env bash
echo "venv constricter $*" >>"$T/tools.log"
EOF
  chmod +x "$T/tree/local/venv/bin/constricter"
  echo 'x = 1' >"$T/tree/scripts/p.py"
  t_run env GH_TOKEN=t FAIL=shfmt "$SCRIPTS/check.sh" --fast
  t_rc 1
  t_out "::error title=shfmt::shfmt failed"
  t_in -x "$T/tools.log" 'venv constricter scripts/p.py' \
    'zizmor --config .github/zizmor.yml --offline .github/workflows files/.github'
}

test_an_unknown_argument_is_refused() {
  t_run "$SCRIPTS/check.sh" --quick
  t_rc 2
  t_out "usage: check.sh [--fast]"
  t_no_out "=="
}

t_main
