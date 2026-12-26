# shellcheck shell=bash
# Helpers shared by the scripts in this directory; sourced, not run.

CI_SCRIPTS_DIR="$(cd -P "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# the tree whose repos/, files/ and rulesets/ the scripts read: this checkout,
# or the one CI_SHARED_DIR names (the tests' fixtures)
CI_SHARED_DIR="${CI_SHARED_DIR:-$(dirname "$CI_SCRIPTS_DIR")}"

# ci_load - reads every repos/<name>.toml into CI_CONFIGS as one JSON list
# (scripts/go/config), or fails when any of them is invalid. Each script runs it
# once before the helpers below, which read CI_CONFIGS.
ci_load() {
  # ci_token's fallback, kept before a script sets GH_TOKEN per target
  CI_GH_TOKEN="${GH_TOKEN:-}"
  CI_CONFIGS="$(CI_SHARED_DIR="$CI_SHARED_DIR" "$CI_SCRIPTS_DIR/go.sh" config)"
}

ci_configs() {
  if [ -z "${CI_CONFIGS:-}" ]; then
    echo "ci_load has not run" >&2
    return 1
  fi
  printf '%s\n' "$CI_CONFIGS"
}

# ci_load_self - reads rulesets/self.toml, this repository's own values in the
# shared main ruleset, into CI_SELF (null without one), and its owner/name into
# CI_SELF_REPO (empty without one). The rulesets and protection checks cover
# this repository's main through it; the sync never reads it.
ci_load_self() {
  CI_SELF="$(CI_SHARED_DIR="$CI_SHARED_DIR" "$CI_SCRIPTS_DIR/go.sh" config --self)"
  # shellcheck disable=SC2034 # the scripts read it
  CI_SELF_REPO="$(jq -r '.repository // empty' <<<"$CI_SELF")"
}

# ci_tmpdir - makes CI_TMP, the one directory a script keeps its temporary
# files in, removed with them when the script exits. -f: from a terminal rm
# asks before each write-protected file, and a clone's packs are that.
ci_tmpdir() {
  CI_TMP="$(mktemp -d "${TMPDIR:-/tmp}/ci-tmp.XXXXXX")"
  trap 'case "$CI_TMP" in */ci-tmp.??????) rm -rf "$CI_TMP" ;; esac' EXIT
}

# ci_shared_paths - prints each path files/ holds, one per line, sorted
ci_shared_paths() {
  (cd "$CI_SHARED_DIR/files" && find . -type f | sed 's|^\./||' | LC_ALL=C sort)
}

# the targets' entries and, once ci_load_self has run, this repository's
ci_entries() {
  ci_configs | jq -c --argjson s "${CI_SELF:-null}" '. + ([$s] - [null])'
}

# _ci_slugs <entries> [NAME...] - prints "owner/name branch" for each of the JSON
# entries, or for each NAME given alone; branch is `-` for an entry with none.
# Fails, naming them, when a NAME is not among them.
_ci_slugs() {
  local entries=$1 unknown
  shift
  unknown="$(jq -r '($ARGS.positional - [.[].name])[]' --args "$@" <<<"$entries")"
  if [ -n "$unknown" ]; then
    echo "repos/ has no target ${unknown//$'\n'/, }" >&2
    return 1
  fi
  jq -r '.[] | select($ARGS.positional == [] or (.name | IN($ARGS.positional[])))
    | "\(.repository) \(.sync_branch // "-")"' --args "$@" <<<"$entries"
}

# ci_covered [NAME...] - prints a row per repository the rulesets and
# protection checks cover: ci_repos' rows, then "owner/name -" for this
# repository. Fails as ci_repos does on a NAME that is neither.
ci_covered() {
  local entries
  entries="$(ci_entries)" || return 1
  _ci_slugs "$entries" "$@"
}

# ci_repos [NAME...] - prints "owner/name branch" for each target, or for each
# NAME given alone, branch being where its sync pull requests go. Fails, naming
# them, when a NAME is no target, so a typo cannot pass as nothing to do; a
# script taking NAME arguments captures the output rather than reading it
# through a process substitution, whose failure it would not see.
# shellcheck disable=SC2120 # NAME is optional
ci_repos() {
  local entries
  entries="$(ci_configs)" || return 1
  _ci_slugs "$entries" "$@"
}

# ci_rows [NAME...] - prints a row per path each target, or each NAME alone,
# receives: the target's name, the path in files/, then any key=value pairs
# its template takes, a space in a value spelled `%20` so the row splits on
# spaces (ci_render decodes it; scripts/go/config keeps `%` out of values). A
# template's pairs are `repo=<name>`, set by nothing but the target's name,
# then the target's `values`, then the path's own. Fails as ci_repos does on a
# NAME that is no target.
# shellcheck disable=SC2120 # NAME is optional
ci_rows() {
  local name path values vars
  local -A template=()
  ci_repos "$@" >/dev/null || return 1
  # unit separators between the fields, since IFS whitespace would merge empty ones
  ci_configs | jq -r '
    def pairs: [to_entries[] | "\(.key)=\(.value | gsub(" "; "%20"))"] | join(" ");
    .[] | select($ARGS.positional == [] or (.name | IN($ARGS.positional[])))
    | .name as $n
    | .templates as $t
    | (.values | pairs) as $v
    | .files[]
    | [$n, ., $v, ($t[.] // {} | pairs)]
    | join("\u001f")' --args "$@" |
    while IFS=$'\x1f' read -r name path values vars; do
      # each path read for markers once, however many targets receive it
      if [ -z "$vars" ] && [ -z "${template[$path]:-}" ]; then
        template[$path]=no
        if ci_is_template "$path"; then template[$path]=yes; fi
      fi
      if [ -n "$vars" ] || [ "${template[$path]}" = yes ]; then
        vars="$values${values:+${vars:+ }}$vars"
        echo "$name $path repo=$name${vars:+ $vars}"
      else
        echo "$name $path"
      fi
    done
}

# ci_targets <name> <rows> - target <name>'s lines of ci_rows' <rows>, without
# the name column, so a script looping over targets runs ci_rows once
ci_targets() {
  awk -v n="$1" '$1 == n { sub(/^[^ ]+ /, ""); print }' <<<"$2"
}

# ci_action_pins - prints "<action> <action>@<sha> # <version>" for each action
# files/ pins, one line per action, sorted. An action files/ pins two ways is
# left out and named on stderr: neither pin is the one to move to.
ci_action_pins() {
  { grep -rhoE 'uses: [A-Za-z0-9._/-]+@[0-9a-f]{40} # [^ ]+' "$CI_SHARED_DIR/files" || true; } |
    sed 's/^uses: //' | LC_ALL=C sort -u |
    awk '{ split($1, a, "@"); n[a[1]]++; pin[a[1]] = $0 }
      END { for (k in n) if (n[k] == 1) print k, pin[k]; else print "files/ pins " k " " n[k] " ways; left out" > "/dev/stderr" }' |
    LC_ALL=C sort
}

# ci_own_pinned <name> <rows> <dir> - prints each file under <dir>/.github,
# relative to <dir>, that pins an action by SHA and that target <name> does not
# receive (ci_rows' <rows>): the pins the sync never moves
ci_own_pinned() {
  local received f
  received="$(ci_targets "$1" "$2" | cut -d' ' -f1)"
  [ -d "$3/.github" ] || return 0
  { grep -rlE 'uses: [A-Za-z0-9._/-]+@[0-9a-f]{40}' "$3/.github" || true; } | LC_ALL=C sort |
    while IFS= read -r f; do
      f="${f#"$3"/}"
      grep -qxF "$f" <<<"$received" || echo "$f"
    done
}

# the branch the sync pull requests come from on every target
# shellcheck disable=SC2034 # the scripts read it
CI_SYNC_BRANCH=ci-sync

# ci_open_pr <slug> <head> <base> <fields> - prints the jq string <fields> of the
# pull request open from branch <head> into <base>, if any
ci_open_pr() {
  gh api "repos/$1/pulls?head=${1%%/*}:$2&base=$3&state=open" --jq ".[0] | select(. != null) | $4"
}

# ci_create_tree <slug> <base tree> <entries> - creates a tree on <base tree>
# from one `path<TAB>mode<TAB>sha` line per entry, and prints its sha
ci_create_tree() {
  printf '%s' "$3" | jq -Rn --arg b "$2" \
    '{base_tree: $b, tree: [inputs | split("\t") | {path: .[0], mode: .[1], type: "blob", sha: .[2]}]}' |
    gh api "repos/$1/git/trees" --input - --jq .sha
}

# ci_check_verified <sha verified reason> - fails, with the reason, unless
# GitHub verified the commit it just answered with
ci_check_verified() {
  [ "$(cut -d' ' -f2 <<<"$1")" = true ] || {
    echo "GitHub did not verify the commit's signature: ${1##* }" >&2
    return 1
  }
}

# ci_move_branch <slug> <branch> <commit> - points the branch at the commit,
# force-moved, or makes it
ci_move_branch() {
  if gh api "repos/$1/git/ref/heads/$2" >/dev/null 2>&1; then
    gh api -X PATCH "repos/$1/git/refs/heads/$2" -f sha="$3" -F force=true >/dev/null
  else
    gh api "repos/$1/git/refs" -f ref="refs/heads/$2" -f sha="$3" >/dev/null
  fi
}

# ci_summary <line>... - appends the lines to the job summary, when there is one
ci_summary() {
  printf '%s\n' "$@" >>"${GITHUB_STEP_SUMMARY:-/dev/null}"
}

# ci_as_target <name> <command>... - runs the command in a subshell under
# set -e, with GH_TOKEN set to target <name>'s token, so a failure stops that
# target alone, and sets CI_RC to its exit status. It returns 0: a caller
# testing it with `if` or `||` would keep set -e off inside the command.
ci_as_target() {
  local name=$1 token
  shift
  set +e
  (
    set -e
    token="$(ci_token "$name")"
    GH_TOKEN="$token" "$@"
  )
  # shellcheck disable=SC2034 # the caller reads it
  CI_RC=$?
  set -e
}

# ci_entry <name> - prints target <name>'s entry, or this repository's, as JSON;
# fails, naming it, when there is none
ci_entry() {
  ci_entries | jq -ec --arg n "$1" 'first(.[] | select(.name == $n)) // error("no target \($n)")'
}

# ci_token_secret <name> - prints the name of the secret holding target
# <name>'s sync token, SYNC_TOKEN_<NAME>; for this repository, the variable
# its own read-only token is passed in.
ci_token_secret() {
  ci_entry "$1" | jq -r .token_secret
}

# ci_token <name> - prints target <name>'s sync token: its SYNC_TOKEN_<NAME>,
# else the GH_TOKEN the script started with (a local run with one token for
# every target). Fails, naming the secret, when neither is set.
ci_token() {
  local var
  var="$(ci_token_secret "$1")" || return 1
  if [ -n "${!var:-}" ]; then
    printf '%s\n' "${!var}"
  elif [ -n "${CI_GH_TOKEN:-}" ]; then
    printf '%s\n' "$CI_GH_TOKEN"
  else
    echo "no token: $var is not set" >&2
    return 1
  fi
}

# ci_ruleset_values <name> - prints the JSON values target <name>, or this
# repository, gives the shared main ruleset.
ci_ruleset_values() {
  ci_entry "$1" | jq -ec .rulesets.main
}

# ci_immutable_releases <name> - prints true or false: whether <name>'s
# releases should be immutable.
ci_immutable_releases() {
  ci_entry "$1" | jq -r .immutable_releases
}

# ci_is_template <path> - files/<path> carries a shared: marker or `__repo__`
ci_is_template() {
  grep -qE '^[[:space:]]*(# |<!-- )shared:(if|unless|else|endif)|__repo__' "$CI_SHARED_DIR/files/$1"
}

# ci_render <path> [key=value...] - prints files/<path> as one target receives
# it. A template marks lines with `shared:if <key>` or `shared:unless <key>`
# up to `shared:endif`, kept when <key> is set or unset, or with
# `shared:if <key>=<value>[,<value>...]`, kept when <key> has one of those
# values; an optional `shared:else` keeps the lines up to `shared:endif` when
# the block's own lines go. Each marker is a `#` comment line, or `<!-- -->` in
# Markdown. It spells a value `__<key>__`; `repo` is the target's name. The
# marker lines never reach the target. A value's spaces arrive as `%20`
# (ci_targets' encoding, since the pairs travel as one line of words). A file
# with neither markers nor values is printed as it is; a `shared:else` outside
# a block, or a second one in a block, fails.
ci_render() {
  local path="$1" src="$CI_SHARED_DIR/files/$1"
  shift
  if [ $# -eq 0 ] && ! ci_is_template "$path"; then
    cat "$src"
    return
  fi
  awk -v vars="$*" '
    BEGIN {
      n = split(vars, kv, " ")
      for (i = 1; i <= n; i++) {
        eq = index(kv[i], "=")
        v = substr(kv[i], eq + 1)
        gsub(/%20/, " ", v)
        val[substr(kv[i], 1, eq - 1)] = v
      }
    }
    /^[[:space:]]*(# |<!-- )shared:(if|unless) [A-Za-z_]+(=[^[:space:]]+)?( -->)?[[:space:]]*$/ {
      cond = $0
      sub(/^[[:space:]]*(# |<!-- )shared:/, "", cond)
      sub(/( -->)?[[:space:]]*$/, "", cond)
      unless = (cond ~ /^unless /)
      sub(/^(if|unless) /, "", cond)
      eq = index(cond, "=")
      hit = 0
      if (eq) {
        k = substr(cond, 1, eq - 1)
        n = split(substr(cond, eq + 1), alts, ",")
        for (i = 1; i <= n; i++) if ((k in val) && val[k] == alts[i]) hit = 1
      } else {
        hit = (cond in val)
      }
      depth++
      skip[depth] = unless ? hit : !hit
      elsed[depth] = 0
      next
    }
    /^[[:space:]]*(# |<!-- )shared:else( -->)?[[:space:]]*$/ {
      if (depth == 0 || elsed[depth]) {
        print FILENAME ":" FNR ": shared:else " (depth ? "repeated in one block" : "outside a block") >"/dev/stderr"
        exit 1
      }
      elsed[depth] = 1
      skip[depth] = !skip[depth]
      next
    }
    /^[[:space:]]*(# |<!-- )shared:endif( -->)?[[:space:]]*$/ { depth--; next }
    {
      for (d = 1; d <= depth; d++) if (skip[d]) next
      line = $0
      for (k in val) gsub("__" k "__", val[k], line)
      print line
    }
  ' "$src"
}

# ci_upload_blob <slug> <file> - uploads the file as a blob and checks GitHub
# stored the bytes git hashes.
ci_upload_blob() {
  local slug=$1 src=$2 sha
  sha="$(base64 <"$src" | tr -d '\n' | jq -Rs '{encoding: "base64", content: .}' |
    gh api "repos/$slug/git/blobs" --input - --jq .sha)"
  [ "$sha" = "$(git hash-object "$src")" ] || {
    echo "blob for $src came back as $sha" >&2
    return 1
  }
}

# Prints git's mode for a file: 100755 if executable, else 100644.
ci_mode() {
  if [ -x "$1" ]; then echo 100755; else echo 100644; fi
}
