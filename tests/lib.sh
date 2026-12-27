# shellcheck shell=bash
# The harness every tests/*_test.sh sources: a fixture tree per test, fake
# commands on PATH, and assertions. A suite defines test_* functions and ends
# with `t_main`, which runs each in a subshell of its own and exits with the
# number that failed.
#
# Each test gets $T, a fresh directory holding bin/ (first on PATH), tree/
# (CI_SHARED_DIR: the repos/, files/ and rulesets/ the scripts read) and the
# checkouts a test makes beside it, so the scripts' default ROOT, tree/'s
# parent, finds them. Scripts run from this checkout's scripts/, the copies
# coverage measures.
set -euo pipefail

TESTS_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
REPO_DIR="$(dirname "$TESTS_DIR")"
# shellcheck disable=SC2034 # read by the suites
SCRIPTS="$REPO_DIR/scripts"
_T_PATH="$PATH"

# t_setup - a fresh $T; the environment the scripts read reset to it
t_setup() {
  T="$(mktemp -d "${TMPDIR:-/tmp}/ci-shared-test.XXXXXX")"
  if [ -n "${_T_TEMPLATE:-}" ]; then
    cp -a "$_T_TEMPLATE/." "$T/"
  else
    mkdir -p "$T/bin" "$T/tree/repos" "$T/tree/files" "$T/tree/rulesets"
    # the shared rulesets, not this repository's own values (t_self)
    cp "$REPO_DIR"/rulesets/*.json "$T/tree/rulesets/"
  fi
  export T PATH="$T/bin:$_T_PATH" CI_SHARED_DIR="$T/tree" GH_LOG="$T/gh.log"
  # every SYNC_ and GITHUB_ variable too: a token of the machine's, or the
  # real job summary of a suite run in Actions, stays out of the fixtures
  # shellcheck disable=SC2046 # variable names, no spaces
  unset GH_TOKEN SOURCE_SHA CI_CONFIGS $(compgen -v | grep -E '^(SYNC|GITHUB)_' || true)
  : >"$GH_LOG"
}

t_cleanup() {
  case ${T:-} in */ci-shared-test.??????) rm -r -- "$T" ;; esac
}

# t_fail <message> - fails the running test
t_fail() {
  echo "  FAIL: $*"
  if [ -f "$T/out" ]; then sed 's/^/    | /' "$T/out"; fi
  exit 1
}

# t_run <command...> - runs it with stdout and stderr in $T/out, its exit
# status in $T_RC
t_run() {
  T_RC=0
  "$@" >"$T/out" 2>&1 || T_RC=$?
}

# t_rc <status> - the last t_run exited <status>
t_rc() {
  [ "$T_RC" = "$1" ] || t_fail "exit $T_RC, wanted $1"
}

# t_in [-x] <file> <text...> - the file holds each <text> (a fixed string;
# -x: a whole line); the file is shown on failure
t_in() {
  local opts=(-qF) f s
  if [ "$1" = -x ]; then
    opts+=(-x)
    shift
  fi
  f=$1
  shift
  for s; do
    grep "${opts[@]}" -- "$s" "$f" || t_fail "no '$s' in $f:"$'\n'"$(cat "$f")"
  done
}

# t_not_in <file> <text...> - the file holds none of them
t_not_in() {
  local f=$1 s
  shift
  for s; do
    if grep -qF -- "$s" "$f"; then t_fail "'$s' in $f"; fi
  done
}

# t_out <text...> - the last t_run printed each <text> (fixed strings)
t_out() {
  t_in "$T/out" "$@"
}

# t_no_out <text...> - the last t_run printed none of them
t_no_out() {
  t_not_in "$T/out" "$@"
}

# t_eq <got> <want> <what>
t_eq() {
  [ "$1" = "$2" ] || t_fail "$3: got '$1', wanted '$2'"
}

# t_file <path> <want> - the file holds exactly <want> and a newline; a <want>
# of `-` is read from stdin
t_file() {
  local want=$2
  [ "$want" != - ] || want="$(cat)"
  [ "$(cat "$1")" = "$want" ] || t_fail "$1 holds '$(cat "$1")', wanted '$want'"
}

# t_match <file> <regex...> - the file has a line matching each extended
# regex; the file is shown on failure
t_match() {
  local f=$1 r
  shift
  for r; do
    grep -qE -- "$r" "$f" || t_fail "no line matching '$r' in $f:"$'\n'"$(cat "$f")"
  done
}

# t_logged <pattern> / t_not_logged <pattern> - an extended regex against the
# fake gh's call log, one "METHOD endpoint" line per call
t_logged() {
  t_match "$GH_LOG" "$1"
}
t_not_logged() {
  if grep -qE -- "$1" "$GH_LOG"; then t_fail "a gh call matched '$1'"; fi
}

# t_fake <name> - writes stdin to $T/bin/<name> as an executable
t_fake() {
  cat >"$T/bin/$1"
  chmod +x "$T/bin/$1"
}

# t_fake_gh - writes a fake `gh api` whose answers stdin's bash decides. The
# prologue parses the call into $method, $ep, $fields (-f/-F values), $input
# (an --input - body) and $jqf (--jq), logs "METHOD endpoint" to $GH_LOG and
# "token endpoint" to $T/tokens.log; the body answers with `reply <json>`
# (filtered through --jq, as gh does) or `fail`, and may use `save_fields <file>`,
# `blob_sha` (of a posted blob) and `first_call <name>` (true once per test).
t_fake_gh() {
  {
    cat <<'EOF'
#!/usr/bin/env bash
set -u
[ "$1" = api ] || exit 2
shift
method="" ep="" jqf="" input="" fields=()
while [ $# -gt 0 ]; do
  case $1 in
  -X) method=$2 && shift 2 ;;
  --jq) jqf=$2 && shift 2 ;;
  --input) input="$(cat)" && shift 2 ;;
  -f | -F) fields+=("$2") && shift 2 ;;
  *) ep=$1 && shift ;;
  esac
done
if [ -z "$method" ]; then
  method=GET
  if [ -n "$input" ] || [ ${#fields[@]} -gt 0 ]; then method=POST; fi
fi
echo "$method $ep" >>"$GH_LOG"
echo "${GH_TOKEN:-} $ep" >>"$T/tokens.log"
reply() {
  if [ -n "$jqf" ]; then jq -r "$jqf" <<<"$1"; else printf '%s\n' "$1"; fi
}
fail() {
  echo "gh: ${1:-HTTP 500}" >&2
  exit 1
}
save_fields() {
  printf '%s\n' "${fields[@]}" >"$1"
}
blob_sha() {
  jq -r .content <<<"$input" | base64 -d | git hash-object --stdin
}
first_call() {
  [ ! -e "$T/$1" ] && : >"$T/$1"
}
EOF
    cat
  } | t_fake gh
}

# t_target <name> [sync_branch] [path...] - writes repos/<name>.toml for
# owner/<name> receiving those paths
t_target() {
  local name=$1 branch=${2:-dev} p
  shift $(($# < 2 ? $# : 2))
  {
    printf 'repository = "owner/%s"\nsync_branch = "%s"\nfiles = [' "$name" "$branch"
    for p; do printf '"%s", ' "$p"; done
    printf ']\n'
  } >"$T/tree/repos/$name.toml"
}

# t_toml <name> - appends stdin to repos/<name>.toml
t_toml() {
  cat >>"$T/tree/repos/$1.toml"
}

# t_self <name> - writes rulesets/self.toml for owner/<name>, then stdin
t_self() {
  {
    printf 'repository = "owner/%s"\n' "$1"
    cat
  } >"$T/tree/rulesets/self.toml"
}

# t_shared <path> [mode] - writes stdin to tree/files/<path>
t_shared() {
  mkdir -p "$(dirname "$T/tree/files/$1")"
  cat >"$T/tree/files/$1"
  [ "${2:-}" != x ] || chmod +x "$T/tree/files/$1"
}

# t_git <dir> <args...> - git with an identity and no signing, so fixtures
# commit the same everywhere
t_git() {
  local dir=$1
  shift
  git -C "$dir" -c user.name=test -c user.email=test@example.invalid \
    -c commit.gpgsign=false -c init.defaultBranch=main "$@"
}

# t_checkout <name> [path=content...] - a checkout at $T/<name> with those
# files committed
t_checkout() {
  local dir="$T/$1" kv
  shift
  mkdir -p "$dir"
  t_git "$dir" init -q
  for kv; do
    mkdir -p "$(dirname "$dir/${kv%%=*}")"
    printf '%s\n' "${kv#*=}" >"$dir/${kv%%=*}"
  done
  t_git "$dir" add -A
  t_git "$dir" commit -q --allow-empty -m fixture
}

# t_own_sources - stubs in tree/files/ for what scripts/own_files.sh copies
t_own_sources() {
  local f
  for f in codeql link-check scorecard tool-versions; do
    echo 'on: push' | t_shared ".github/workflows/$f.yml"
  done
  echo 'version: 2' | t_shared .github/dependabot.yml
  echo 'local/' | t_shared .gitignore
  echo '[extend]' | t_shared .gitleaks.toml
  echo 'version = 1' | t_shared REUSE.toml
  echo 'version: "2"' | t_shared .golangci.yml
}

# t_main - runs every test_* function this suite defines, or those T_ONLY (an
# extended regex) matches. A suite's `t_once` builds a fixture once, in a $T each
# test starts as a copy of, so it holds no path into $T and exports nothing.
t_main() {
  local fn rc pass=0 failed=0 suite
  suite="$(basename "$0" .sh)"
  if declare -F t_once >/dev/null; then
    _T_TEMPLATE="$(
      set -e
      t_setup
      t_once >&2
      printf '%s' "$T"
    )"
  fi
  for fn in $(declare -F | awk -v only="${T_ONLY:-.}" '$3 ~ /^test_/ && $3 ~ only { print $3 }'); do
    # outside any `if`, and set -e again inside: a subshell inherits the +e
    set +e
    (
      set -e
      trap t_cleanup EXIT
      t_setup
      "$fn"
    )
    rc=$?
    set -e
    if [ "$rc" = 0 ]; then
      pass=$((pass + 1))
    else
      failed=$((failed + 1))
      echo "$suite: $fn failed"
    fi
  done
  T="${_T_TEMPLATE:-}" t_cleanup
  echo "$suite: $pass passed, $failed failed"
  exit "$failed"
}
