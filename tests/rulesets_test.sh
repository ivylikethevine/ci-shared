#!/usr/bin/env bash
# scripts/go/rulesets: renders the shared rulesets with a target's own values,
# diffs them against a fake GitHub's live ones, and names what it cannot
# render, read or compare.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# a with every optional rule, b with none
fixture() {
  t_target a dev
  t_toml a <<'EOF'
[rulesets.main]
required_status_checks = [{ context = "tests", integration_id = 1 }]
code_scanning_tools = ["CodeQL"]
code_quality = true
code_coverage = { minimum_coverage = 80, max_coverage_drop = 2 }
EOF
  t_target b dev
}

test_render_main_adds_each_target_value() {
  t_run "$SCRIPTS/go.sh" rulesets render a main
  t_rc 0
  t_eq "$(jq -c '[.rules[].type]' "$T/out")" \
    '["deletion","non_fast_forward","required_signatures","pull_request","required_status_checks","code_scanning","code_coverage","code_quality"]' "a's rules"
  t_eq "$(jq -c '.rules[] | select(.type == "required_status_checks") | .parameters.required_status_checks' "$T/out")" \
    '[{"context":"tests","integration_id":1}]' "a's checks"
  t_eq "$(jq -c '.rules[] | select(.type == "code_coverage") | .parameters' "$T/out")" \
    '{"minimum_coverage":80,"max_coverage_drop":2}' "a's coverage"
  t_run "$SCRIPTS/go.sh" rulesets render b main
  t_rc 0
  t_eq "$(jq -c '[.rules[].type]' "$T/out")" \
    '["deletion","non_fast_forward","required_signatures","pull_request","required_status_checks"]' "b's rules"
}

test_render_dev_and_stable_are_the_shared_files() {
  local kind
  for kind in dev stable; do
    t_run "$SCRIPTS/go.sh" rulesets render a "$kind"
    t_rc 0
    cmp -s "$T/out" "$REPO_DIR/rulesets/$kind.json" || t_fail "$kind differs from rulesets/$kind.json"
  done
}

test_render_refuses_bad_arguments() {
  t_run "$SCRIPTS/go.sh" rulesets render a release
  t_rc 2
  t_out "unknown ruleset release: main, dev or stable"
  t_run "$SCRIPTS/go.sh" rulesets render a
  t_rc 2
  t_out "usage: "
  t_run "$SCRIPTS/go.sh" rulesets render nobody main
  t_rc 1
  t_run "$SCRIPTS/go.sh" rulesets
  t_rc 2
  t_out "render NAME main|dev|stable | diff [NAME...]"
}

# The live rulesets are a's, rendered and dressed as GitHub returns them, with
# DRIFT changing one rule, MISSING dropping dev's, HIDDEN leaving out main's
# bypass_actors as GitHub does for a token that cannot edit it, and READ_ERROR
# failing stable's read. Actions require SHA pins and releases are not
# immutable, unless UNPINNED or IMMUTABLE says otherwise; SETTINGS is `hidden`
# (403) or `error` (500) for both.
t_once() {
  fixture
  local kind id=0
  # a second bypass actor, with no id, which GitHub lists first
  jq '.bypass_actors += [{actor_id: null, actor_type: "OrganizationAdmin", bypass_mode: "always"}]' \
    "$T/tree/rulesets/main.json" >"$T/main.json"
  mv "$T/main.json" "$T/tree/rulesets/main.json"
  for kind in main dev stable; do
    id=$((id + 1))
    "$SCRIPTS/go.sh" rulesets render a "$kind" | jq --argjson id "$id" '
      . + {id: $id, node_id: "x", source: "owner/a",
        source_type: "Repository", _links: {}, created_at: "t", updated_at: "t",
        current_user_can_bypass: "never"}
      | .rules |= reverse | .conditions.ref_name.include |= reverse
      | if .bypass_actors then .bypass_actors |= reverse else . end' >"$T/live-$kind.json"
  done
  t_fake_gh <<'EOF'
case $ep in
*/rulesets\?includes_parents=false)
  [ -z "${LIST_ERROR:-}" ] || fail
  [ -n "${MISSING:-}" ] || reply '[{"id":1,"name":"protect-main"},{"id":2,"name":"protect-dev"},{"id":3,"name":"protect-stable"}]'
  [ -z "${MISSING:-}" ] || reply '[{"id":1,"name":"protect-main"},{"id":3,"name":"protect-stable"}]'
  ;;
*/rulesets/1)
  if [ -n "${DRIFT:-}" ]; then
    jq '.rules |= map(select(.type != "code_quality"))' "$T/live-main.json"
  elif [ -n "${HIDDEN:-}" ]; then
    jq 'del(.bypass_actors)' "$T/live-main.json"
  else
    cat "$T/live-main.json"
  fi
  ;;
*/rulesets/2) cat "$T/live-dev.json" ;;
*/rulesets/3)
  [ -z "${READ_ERROR:-}" ] || fail
  cat "$T/live-stable.json"
  ;;
*/actions/permissions | */immutable-releases)
  case ${SETTINGS:-} in
  hidden) fail "Resource not accessible by personal access token (HTTP 403)" ;;
  error) fail ;;
  esac
  case $ep in
  */actions/permissions) reply "{\"enabled\":true,\"sha_pinning_required\":$([ -n "${UNPINNED:-}" ] && echo false || echo true)}" ;;
  *)
    [ -n "${IMMUTABLE:-}" ] || fail "Not Found (HTTP 404)"
    reply '{"enabled":true,"enforced_by_owner":false}'
    ;;
  esac
  ;;
*) fail "unexpected $ep" ;;
esac
EOF
}

test_diff_matches_rulesets_as_github_returns_them() {
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" rulesets diff a
  t_rc 0
  t_not_logged owner/b
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" rulesets diff nope
  t_rc 1
  t_out "repos/ has no target nope"
}

test_diff_shows_drift_and_missing_rulesets() {
  t_run env GH_TOKEN=t DRIFT=1 MISSING=1 "$SCRIPTS/go.sh" rulesets diff a
  t_rc 2
  t_out "--- a main (live)" "+++ a main (shared)" '"type": "code_quality"' "a: no protect-dev ruleset"
}

test_diff_compares_hidden_bypass_actors_without_them() {
  t_run env GH_TOKEN=t HIDDEN=1 "$SCRIPTS/go.sh" rulesets diff a
  t_rc 0
  t_out "a main: bypass_actors hidden from this token; compared without them"
  t_no_out "a dev: bypass_actors hidden"
  t_run env GH_TOKEN=t HIDDEN=1 DRIFT=1 "$SCRIPTS/go.sh" rulesets diff a
  t_rc 1
  t_out '"type": "code_quality"'
}

test_diff_counts_a_ruleset_it_cannot_read() {
  t_run env GH_TOKEN=t READ_ERROR=1 "$SCRIPTS/go.sh" rulesets diff a
  t_rc 1
  t_out "a: cannot read its protect-stable ruleset"
}

test_diff_reads_each_target_with_its_own_token() {
  t_run env GH_TOKEN=shared SYNC_TOKEN_A=own "$SCRIPTS/go.sh" rulesets diff
  t_in "$T/tokens.log" "own repos/owner/a/rulesets?includes_parents=false" "shared repos/owner/b/rulesets?includes_parents=false"
  t_not_in "$T/tokens.log" "shared repos/owner/a/" "own repos/owner/b/"
  t_run env SYNC_TOKEN_A=own "$SCRIPTS/go.sh" rulesets diff
  t_rc 1
  t_out "no token: SYNC_TOKEN_B is not set"
}

test_diff_checks_sha_pinning_and_immutable_releases() {
  t_run env GH_TOKEN=t UNPINNED=1 IMMUTABLE=1 "$SCRIPTS/go.sh" rulesets diff a
  t_rc 2
  t_out "a: actions are not required to be pinned to a full-length commit SHA" \
    "a: immutable releases enabled is true, but immutable_releases is false"
  echo 'immutable_releases = true' | t_toml b
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" rulesets diff b
  t_out "b: immutable releases enabled is false, but immutable_releases is true"
  t_run env GH_TOKEN=t IMMUTABLE=1 "$SCRIPTS/go.sh" rulesets diff b
  t_no_out "immutable releases enabled"
}

test_diff_names_settings_hidden_from_the_token() {
  t_run env GH_TOKEN=t SETTINGS=hidden "$SCRIPTS/go.sh" rulesets diff a
  t_rc 0
  t_out "a: Actions settings hidden from this token; SHA pinning not compared" \
    "a: immutable releases hidden from this token; not compared"
  t_run env GH_TOKEN=t SETTINGS=error "$SCRIPTS/go.sh" rulesets diff a
  t_rc 2
  t_out "a: cannot read its Actions settings" "a: cannot read whether its releases are immutable"
}

# rulesets/self.toml: this repository's main alone, with its own token
test_diff_covers_its_own_main_alone() {
  t_self own <<'EOF'
[rulesets.main]
required_status_checks = [{ context = "tests", integration_id = 1 }]
code_scanning_tools = ["CodeQL"]
code_quality = true
code_coverage = { minimum_coverage = 80, max_coverage_drop = 2 }
EOF
  t_run "$SCRIPTS/go.sh" rulesets render own main
  t_rc 0
  t_eq "$(jq -c '.rules[] | select(.type == "required_status_checks") | .parameters.required_status_checks' "$T/out")" \
    '[{"context":"tests","integration_id":1}]' "own's checks"
  t_run env SYNC_TOKEN_OWN=o "$SCRIPTS/go.sh" rulesets diff own
  t_rc 0
  t_logged 'repos/owner/own/rulesets/1$'
  t_not_logged 'repos/owner/own/rulesets/[23]$'
  t_not_logged owner/a
  t_in "$T/tokens.log" "o repos/owner/own/rulesets?includes_parents=false"
  : >"$GH_LOG"
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" rulesets diff a own
  t_rc 0
  t_logged owner/a/
  t_logged owner/own/
  t_not_logged owner/b/
  # every repository: b's main alone differs from the fake's
  : >"$GH_LOG"
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" rulesets diff
  t_rc 1
  t_out "--- b main (live)"
  t_logged owner/own/
}

test_refuses_a_tree_it_cannot_read() {
  t_target a main missing.txt
  t_run "$SCRIPTS/go.sh" rulesets render a dev
  t_rc 1
  t_out "repos/a.toml: missing.txt is listed but files/missing.txt does not exist"
  rm "$T/tree/repos/a.toml"
  fixture
  rm "$T/tree/rulesets/stable.json"
  t_run "$SCRIPTS/go.sh" rulesets render a stable
  t_rc 1
  t_out "rulesets: open $T/tree/rulesets/stable.json: no such file or directory"
  jq '. + {surprise: true}' "$REPO_DIR/rulesets/main.json" >"$T/tree/rulesets/main.json"
  t_run "$SCRIPTS/go.sh" rulesets render a main
  t_rc 1
  t_out 'rulesets: json: unknown field "surprise"'
}

test_diff_names_what_it_cannot_render_or_compare() {
  t_once
  echo '{' >"$T/tree/rulesets/dev.json"
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" rulesets diff a
  t_rc 1
  t_out "a: cannot render its dev ruleset: not a ruleset: unexpected EOF"
  cp "$REPO_DIR/rulesets/dev.json" "$T/tree/rulesets/dev.json"
  # built first, since go itself needs TMPDIR, and run as go.sh runs it
  "$SCRIPTS/go.sh" --build rulesets
  t_run env GH_TOKEN=t TMPDIR="$T/nowhere" "${CI_GO_BIN:-$REPO_DIR/local/bin}/rulesets" diff a
  t_rc 3
  t_out "a: cannot compare its protect-main ruleset: copies: stat $T/nowhere: no such file or directory"
}

test_diff_counts_each_target_it_cannot_read() {
  t_run env GH_TOKEN=t LIST_ERROR=1 "$SCRIPTS/go.sh" rulesets diff
  t_rc 2
  t_out "a: cannot list its rulesets" "b: cannot list its rulesets"
}

t_main
