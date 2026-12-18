#!/usr/bin/env bash
# scripts/mise_lock.sh: the lock it writes carries each tool's entry inside the
# fragment's markers for that tool, a relock keeps the entries it has and a bump
# moves them, and --check names each way the lock, its markers or a target's
# rendering can part from the fragment. A fake `mise lock` keeps the lock's
# entries for the fragment's tools in key order, adds one at 1.0 for a tool it
# lacks (refused offline), and moves every entry to 2.0 on --bump.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

FRAGMENT=.config/mise/conf.d/ci-tools.toml
LOCK=.config/mise/mise.lock

fake_mise() {
  t_fake mise <<'EOF'
#!/usr/bin/env bash
trusted=no
[ "${MISE_TRUSTED_CONFIG_PATHS:-}" != "$PWD" ] || trusted=yes
{
  echo "mise $*"
  echo "platforms=${MISE_LOCKFILE_PLATFORMS:-} age=${MISE_MINIMUM_RELEASE_AGE:-} lockfile=${MISE_LOCKFILE:-} offline=${MISE_OFFLINE:-} global=${MISE_GLOBAL_CONFIG_FILE##*/} trusted=$trusted"
} >>"$T/mise.log"
[ "$1" = lock ] || exit 3
if [ -n "${MISE_FAIL:-}" ]; then
  echo "mise ERROR mise broke"
  echo "mise ERROR Version: 1.0"
  echo "mise ERROR Run with --verbose or MISE_VERBOSE=1 for more information"
  exit 1
fi
frag=.config/mise/conf.d/ci-tools.toml lock=.config/mise/mise.lock have=/dev/null
[ ! -f "$lock" ] || have="$lock"
# mise's own key: a bare word loses its quotes
keys="$(awk '
  /^\[tools\]/ { t = 1; next }
  /^\[tools\./ { k = $0; sub(/^\[tools\./, "", k); sub(/\]$/, "", k); t = 0 }
  /^\[/ && !k { t = 0; next }
  t && /^[^#[:space:]][^=]*=/ { k = $0; sub(/[[:space:]]*=.*/, "", k) }
  k { if (k ~ /^"[A-Za-z0-9_-]+"$/) k = substr(k, 2, length(k) - 2); print k; k = "" }
' "$frag" | LC_ALL=C sort)"
out="$(mktemp "$T/lock.XXXXXX")"
printf '# @generated\n\nlockfile_version = 5\n' >"$out"
while IFS= read -r k; do
  [ -n "$k" ] || continue
  block="$(awk -v h="[[tools.$k]]" '$0 == h { on = 1; print; next } /^\[\[tools\./ { on = 0 } on' "$have")"
  if [ -z "$block" ]; then
    if [ -n "${MISE_OFFLINE:-}" ]; then
      echo "$k is not in the lock, and mise is offline"
      exit 1
    fi
    block="$(printf '[[tools.%s]]\nversion = "1.0"\n\n[tools.%s."platforms.linux-x64"]\nurl = "u"' "$k" "$k")"
  fi
  if [ "${2:-}" = --bump ]; then block="${block//version = \"1.0\"/version = \"2.0\"}"; fi
  printf '\n%s\n' "$block" >>"$out"
done <<<"$keys"
mv "$out" "$lock"
EOF
}

# a fragment whose `two` only target `a` receives and `three` every target but
# `a`, both targets receiving the fragment and the lock
fixture() {
  fake_mise
  t_shared "$FRAGMENT" <<'EOF'
# shared:unless repo
# ci-shared's note
# shared:endif
[tools]
one = "latest"
# shared:if repo=a
"aqua:o/two" = "latest"
# shared:endif
# shared:unless repo=a

[tools.three]
version = "latest"
url = "u"
# shared:endif
EOF
  t_target a main "$FRAGMENT" "$LOCK"
  t_target b main "$FRAGMENT" "$LOCK"
}

WANT='# @generated

lockfile_version = 5
# shared:if repo=a

[[tools."aqua:o/two"]]
version = "1.0"

[tools."aqua:o/two"."platforms.linux-x64"]
url = "u"
# shared:endif

[[tools.one]]
version = "1.0"

[tools.one."platforms.linux-x64"]
url = "u"
# shared:unless repo=a

[[tools.three]]
version = "1.0"

[tools.three."platforms.linux-x64"]
url = "u"
# shared:endif'

test_a_lock_carries_the_fragments_markers() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  t_rc 0
  t_file "$T/tree/files/$LOCK" "$WANT"
  t_in "$T/mise.log" 'mise lock' \
    'platforms=linux-x64,macos-arm64 age=7d lockfile=1 offline= global=.none.toml trusted=yes'
}

test_a_relock_keeps_the_entries_it_has() {
  fixture
  printf '%s\n' "${WANT//version = \"1.0\"/version = \"1.5\"}" | t_shared "$LOCK"
  t_run "$SCRIPTS/mise_lock.sh"
  t_rc 0
  t_file "$T/tree/files/$LOCK" "${WANT//version = \"1.0\"/version = \"1.5\"}"
}

test_a_bump_moves_every_entry() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh" --bump
  t_rc 0
  t_file "$T/tree/files/$LOCK" "${WANT//version = \"1.0\"/version = \"2.0\"}"
  t_in "$T/mise.log" 'mise lock --bump'
}

test_a_key_mise_spells_otherwise_fails_the_lock() {
  fixture
  printf '[tools]\n"plain" = "latest"\n' | t_shared "$FRAGMENT"
  t_run "$SCRIPTS/mise_lock.sh"
  t_rc 1
  t_out 'the lock holds plain, which the fragment does not list'
  [ ! -e "$T/tree/files/$LOCK" ] || t_fail "wrote a lock"
}

test_a_fragment_with_shared_else_fails_the_lock() {
  fixture
  printf '[tools]\n# shared:if repo=a\none = "latest"\n# shared:else\ntwo = "latest"\n# shared:endif\n' | t_shared "$FRAGMENT"
  t_run "$SCRIPTS/mise_lock.sh"
  t_rc 1
  t_out 'shared:else has no place in the fragment'
}

test_a_tree_without_the_fragment_has_nothing_to_lock_or_check() {
  t_run "$SCRIPTS/mise_lock.sh"
  t_rc 1
  t_out "files/$FRAGMENT is missing: there is nothing to lock"
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 0
  [ ! -s "$T/out" ] || t_fail "printed $(cat "$T/out")"
}

test_an_unknown_argument_is_refused() {
  t_run "$SCRIPTS/mise_lock.sh" --nope
  t_rc 2
  t_out 'usage: scripts/mise_lock.sh [--bump | --check]'
}

test_check_passes_a_lock_the_script_wrote() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  t_rc 0
  : >"$T/mise.log"
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 0
  [ ! -s "$T/out" ] || t_fail "printed $(cat "$T/out")"
  # the whole lock and each target's, each offline
  [ "$(grep -c 'offline=1' "$T/mise.log")" = 3 ] || t_fail "$(cat "$T/mise.log")"
}

test_check_wants_a_lock() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 1
  t_out "repos/a.toml: $LOCK is listed but files/$LOCK does not exist"
}

test_check_names_a_tool_the_lock_lacks() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  awk '{ print } /^one = / { print "four = \"latest\"" }' "$T/tree/files/$FRAGMENT" >"$T/fragment"
  t_shared "$FRAGMENT" <"$T/fragment"
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 3
  t_out "files/$LOCK: mise could not lock the fragment offline: four is not in the lock, and mise is offline" \
    'a: mise could not cut the lock down offline: four is not in the lock' \
    'b: mise could not cut the lock down offline: four is not in the lock'
}

test_check_names_an_entry_the_fragment_dropped() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  printf '[tools]\none = "latest"\n# shared:if repo=a\n"aqua:o/two" = "latest"\n# shared:endif\n' | t_shared "$FRAGMENT"
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 2
  t_out "files/$LOCK does not cover files/$FRAGMENT: run scripts/mise_lock.sh" \
    "b: its rendering of $LOCK is not the lock mise cuts down to its tools"
  t_no_out 'a: '
}

test_check_names_a_fragment_the_markers_cannot_follow() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  # the same tools, so the lock still covers them, but an else block
  printf '[tools]\none = "latest"\n# shared:if repo=a\n"aqua:o/two" = "latest"\n# shared:else\n# shared:endif\n\n[tools.three]\nversion = "latest"\n' |
    t_shared "$FRAGMENT"
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_out "files/$LOCK: $T/tree/files/$FRAGMENT:5: shared:else has no place in the fragment"
}

test_check_names_stale_markers_and_each_rendering_they_break() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  printf '%s\n' "${WANT/shared:if repo=a/shared:if repo=b}" | t_shared "$LOCK"
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 3
  t_out "files/$LOCK: its markers are not files/$FRAGMENT's: run scripts/mise_lock.sh" \
    "a: its rendering of $LOCK is not the lock mise cuts down to its tools" \
    "b: its rendering of $LOCK is not the lock mise cuts down to its tools"
}

test_check_names_a_lock_without_its_fragment() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  t_target lone main "$LOCK"
  # a target receiving neither is no concern of the check
  t_target other main
  t_run "$SCRIPTS/mise_lock.sh" --check
  t_rc 1
  t_out "lone: receives $LOCK but not $FRAGMENT"
}

test_check_names_mise_failing() {
  fixture
  t_run "$SCRIPTS/mise_lock.sh"
  t_run env MISE_FAIL=1 "$SCRIPTS/mise_lock.sh" --check
  t_rc 3
  # the reason, not mise's footer
  t_out "files/$LOCK: mise could not lock the fragment offline: mise ERROR mise broke" \
    'a: mise could not cut the lock down offline: mise ERROR mise broke'
  t_no_out 'Run with --verbose'
}

t_main
