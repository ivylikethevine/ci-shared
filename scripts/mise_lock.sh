#!/usr/bin/env bash
# The shared mise lock: files/.config/mise/mise.lock, every tool the
# unrendered fragment (files/.config/mise/conf.d/ci-tools.toml) lists, each
# tool's entry inside the `shared:` markers its line has there, so each target
# renders it to the lock of its own tools.
#
#   scripts/mise_lock.sh            relock: a tool new to the fragment gets an
#                                   entry, the rest stay as they are
#   scripts/mise_lock.sh --bump     move each tool to its newest release past
#                                   the cooldown
#   scripts/mise_lock.sh --check    offline: the lock covers the fragment, its
#                                   markers are the fragment's, and each target's
#                                   rendering is the lock mise itself cuts down
#                                   to that target's tools
#
# The first two reach GitHub and the registries; --check reads nothing but the
# tree. Each prints one line per difference and exits with their number;
# scripts/check.sh runs --check.
set -euo pipefail

# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

FRAGMENT=.config/mise/conf.d/ci-tools.toml
LOCK=.config/mise/mise.lock
# the platforms every lock holds: the runners', and a developer's Mac
PLATFORMS=linux-x64,macos-arm64
# mirrors `cooldown: default-days` in files/.github/dependabot.yml
COOLDOWN=7d

mode=lock
case ${1:-} in
'') ;;
--bump) mode=bump ;;
--check) mode=check ;;
*)
  echo "usage: scripts/mise_lock.sh [--bump | --check]" >&2
  exit 2
  ;;
esac

ci_tmpdir

# strip <file> - the file without its `shared:` marker lines
strip() {
  grep -vE '^[[:space:]]*# shared:(if|unless|else|endif)' "$1" || true
}

# mise_in <dir> <args...> - mise run in <dir> against that tree alone: no
# global config, the dir's configs trusted, the lock's platforms and cooldown
mise_in() {
  local dir=$1
  shift
  (cd "$dir" && NO_COLOR=1 MISE_GLOBAL_CONFIG_FILE="$dir/.none.toml" MISE_TRUSTED_CONFIG_PATHS="$dir" \
    MISE_LOCKFILE=1 MISE_LOCKFILE_PLATFORMS="$PLATFORMS" MISE_MINIMUM_RELEASE_AGE="$COOLDOWN" \
    mise "$@")
}

# why <log> - the last line of mise's log that says something: not its
# "Run with --verbose" or version footer
why() {
  grep -v -E 'Run with --verbose|ERROR Version:' "$1" | tail -n 1
}

# tree <dir> <fragment> <lock> - a project at <dir> holding the two files
tree() {
  mkdir -p "$1/.config/mise/conf.d"
  cp "$2" "$1/$FRAGMENT"
  if [ -n "$3" ]; then cp "$3" "$1/$LOCK"; fi
}

# annotate <fragment> <lock> - prints the lock with each tool's entry inside
# the markers its key has in the fragment. Fails on a `shared:else` in the
# fragment, which a tool's entry could not follow, or on an entry the fragment
# does not list.
# shellcheck disable=SC2016 # awk's $vars, not the shell's
annotate() {
  awk '
    FNR == NR {
      if ($0 ~ /^[[:space:]]*# shared:else/) {
        print FILENAME ":" FNR ": shared:else has no place in the fragment" >"/dev/stderr"
        exit 1
      }
      if ($0 ~ /^[[:space:]]*# shared:(if|unless)/) { stack[++depth] = $0; next }
      if ($0 ~ /^[[:space:]]*# shared:endif/) { depth--; next }
      if ($0 ~ /^\[tools\]/) { tools = 1; next }
      if ($0 ~ /^\[tools\./) { key = $0; sub(/^\[tools\./, "", key); sub(/\][[:space:]]*$/, "", key); tools = 0 }
      else if ($0 ~ /^\[/) { tools = 0; next }
      else if (tools && $0 ~ /^[^#[:space:]][^=]*=/) { key = $0; sub(/[[:space:]]*=.*/, "", key) }
      else next
      c = ""
      for (d = 1; d <= depth; d++) c = c stack[d] "\n"
      cond[key] = c
      open[key] = depth
      next
    }
    function flush() { for (; blanks > 0; blanks--) print "" }
    /^\[\[tools\./ {
      key = $0; sub(/^\[\[tools\./, "", key); sub(/\]\][[:space:]]*$/, "", key)
      if (!(key in cond)) {
        print "the lock holds " key ", which the fragment does not list" >"/dev/stderr"
        exit 1
      }
      for (; shut > 0; shut--) print "# shared:endif"
      printf "%s", cond[key]
      shut = open[key]
      flush()
      print
      next
    }
    /^$/ { blanks++; next }
    { flush(); print }
    END { flush(); for (; shut > 0; shut--) print "# shared:endif" }
  ' "$1" "$2"
}

src_fragment="$CI_SHARED_DIR/files/$FRAGMENT"
src_lock="$CI_SHARED_DIR/files/$LOCK"
# a tree that ships no mise tools has nothing to check, and nothing to lock
if [ ! -f "$src_fragment" ]; then
  [ "$mode" = check ] && exit 0
  echo "files/$FRAGMENT is missing: there is nothing to lock" >&2
  exit 1
fi

if [ "$mode" != check ]; then
  have=''
  if [ -f "$src_lock" ]; then
    strip "$src_lock" >"$CI_TMP/stripped"
    have="$CI_TMP/stripped"
  fi
  tree "$CI_TMP/full" "$src_fragment" "$have"
  args=(lock)
  if [ "$mode" = bump ]; then args+=(--bump); fi
  mise_in "$CI_TMP/full" "${args[@]}"
  annotate "$src_fragment" "$CI_TMP/full/$LOCK" >"$CI_TMP/annotated"
  mv "$CI_TMP/annotated" "$src_lock"
  exit 0
fi

# fails, naming it, when a target lists a lock files/ lacks
ci_load

found=0
# report <line> - one difference
report() {
  echo "$1"
  found=$((found + 1))
}

# the whole lock: mise, offline, would write the same bytes for the whole
# fragment, and the markers are the ones the fragment gives
strip "$src_lock" >"$CI_TMP/stripped"
tree "$CI_TMP/full" "$src_fragment" "$CI_TMP/stripped"
if ! MISE_OFFLINE=1 mise_in "$CI_TMP/full" lock >"$CI_TMP/full.log" 2>&1; then
  report "files/$LOCK: mise could not lock the fragment offline: $(why "$CI_TMP/full.log")"
elif ! cmp -s "$CI_TMP/stripped" "$CI_TMP/full/$LOCK"; then
  report "files/$LOCK does not cover files/$FRAGMENT: run scripts/mise_lock.sh"
elif ! annotate "$src_fragment" "$CI_TMP/stripped" >"$CI_TMP/annotated" 2>"$CI_TMP/annotate.log"; then
  report "files/$LOCK: $(cat "$CI_TMP/annotate.log")"
elif ! cmp -s "$CI_TMP/annotated" "$src_lock"; then
  report "files/$LOCK: its markers are not files/$FRAGMENT's: run scripts/mise_lock.sh"
fi

# each target's: the rendered lock is what mise cuts the whole one down to
rows="$(ci_rows)"
# shellcheck disable=SC2086 # $vars is key=value words, split on purpose
while read -r name path vars; do
  [ "$path" = "$LOCK" ] || continue
  frag="$(awk -v n="$name" -v p="$FRAGMENT" '$1 == n && $2 == p { $1 = $2 = ""; print "x" $0 }' <<<"$rows")"
  if [ -z "$frag" ]; then
    report "$name: receives $LOCK but not $FRAGMENT"
    continue
  fi
  frag="${frag#x}"
  dir="$CI_TMP/$name"
  ci_render "$FRAGMENT" $frag >"$CI_TMP/$name.fragment"
  ci_render "$LOCK" $vars >"$CI_TMP/$name.lock"
  tree "$dir" "$CI_TMP/$name.fragment" "$CI_TMP/stripped"
  if ! MISE_OFFLINE=1 mise_in "$dir" lock >"$CI_TMP/$name.log" 2>&1; then
    report "$name: mise could not cut the lock down offline: $(why "$CI_TMP/$name.log")"
  elif ! cmp -s "$CI_TMP/$name.lock" "$dir/$LOCK"; then
    report "$name: its rendering of $LOCK is not the lock mise cuts down to its tools"
  fi
done <<<"$rows"

exit $((found > 255 ? 255 : found))
