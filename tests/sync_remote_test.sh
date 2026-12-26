#!/usr/bin/env bash
# scripts/go/sync-remote against a fake GitHub: one commit and one pull request
# per target that differs, each written with its own token, nothing written on
# a dry run, and nothing to a target that fails its protection check or a
# call.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# A fake gh answering what the sync reads and writes, its signing key, and
# targets a (two files, one in line already) and b (one file).
# $T/listing.json is the base branch's tree; SCENARIO bends one answer:
# unprotected, unprotected-a (owner/a alone), truncated, bad-blob, tree-error,
# bad-commit, unverified, branch-exists, pr-open, pr-draft, and a failed
# head-error, listing-error, commit-error, pulls-error or pr-error. A read
# fails with a 403, which gh's client does not try again.
t_once() {
  ssh-keygen -q -t ed25519 -N '' -C sync -f "$T/key"
  echo same | t_shared same.txt
  printf '#!/bin/sh\n' | t_shared new.sh x
  t_target a dev same.txt new.sh
  t_target b main same.txt
  jq -n --arg s "$(git hash-object "$T/tree/files/same.txt")" \
    '[{path: "same.txt", mode: "100644", type: "blob", sha: $s}]' >"$T/listing.json"
  t_fake_gh <<'EOF'
s=${SCENARIO:-}
case "$method $ep" in
"GET "*/git/matching-refs/heads/*) reply "[{\"ref\":\"refs/heads/${ep##*/}\"}]" ;;
"GET "*/rules/branches/*)
  case "$s $ep" in
  "unprotected "* | "unprotected-a repos/owner/a/"*) reply '[]' ;;
  *) reply '[{"type":"pull_request","ruleset_id":1},{"type":"non_fast_forward","ruleset_id":1},{"type":"deletion","ruleset_id":1}]' ;;
  esac
  ;;
"GET "*/rulesets/1) reply '{"id":1,"name":"r","enforcement":"active","current_user_can_bypass":"never"}' ;;
"GET "*/git/ref/heads/ci-sync) [ "$s" = branch-exists ] && reply '{}' || fail "HTTP 404" ;;
"GET "*/git/ref/heads/*)
  [ "$s" != head-error ] || fail "HTTP 403: no head"
  reply '{"object":{"sha":"head1"}}'
  ;;
"GET "*/git/commits/head1) reply '{"tree":{"sha":"tree1"}}' ;;
"GET "*/git/trees/tree1*)
  [ "$s" != listing-error ] || fail "HTTP 403: no listing"
  jq --argjson t "$(cat "$T/listing.json")" \
    '{truncated: ($s == "truncated"), tree: $t}' --arg s "$s" -n | reply "$(cat)"
  ;;
"POST "*/git/blobs)
  sha="$(blob_sha)"
  [ "$s" != bad-blob ] || sha=0000000000000000000000000000000000000000
  reply "{\"sha\":\"$sha\"}"
  ;;
"POST "*/git/trees)
  [ "$s" != tree-error ] || fail
  printf '%s\n' "$input" >"$T/tree.json"
  reply '{"sha":"tree2"}'
  ;;
"POST "*/git/commits)
  [ "$s" != commit-error ] || fail "HTTP 422: no commit"
  printf '%s\n' "$input" >"$T/commit.json"
  # the object GitHub stores: the signature as a gpgsig header
  sha="$(jq -j '
    def who: "\(.name) <\(.email)> \(.date | fromdate) +0000";
    "tree \(.tree)\nparent \(.parents[0])\nauthor \(.author | who)\ncommitter \(.committer | who)\n"
    + "gpgsig \(.signature | gsub("\n"; "\n "))\n\n\(.message)"' <<<"$input" |
    git hash-object --literally -t commit --stdin)"
  [ "$s" != bad-commit ] || sha=1111111111111111111111111111111111111111
  echo "$sha" >"$T/commit.sha"
  [ "$s" = unverified ] && v='false,"reason":"no_user"' || v='true,"reason":"valid"'
  reply "{\"sha\":\"$sha\",\"verification\":{\"verified\":$v}}"
  ;;
"PATCH "*/git/refs/heads/ci-sync | "POST "*/git/refs) save_fields "$T/ref.txt" ;;
"GET "*/pulls\?*)
  case $s in
  pulls-error) fail "HTTP 403: no pulls" ;;
  pr-open | pr-draft) reply "[{\"number\":7,\"node_id\":\"PR_7\",\"draft\":$([ "$s" = pr-draft ] && echo true || echo false),\"html_url\":\"https://example.invalid/pull/7\"}]" ;;
  *) reply '[]' ;;
  esac
  ;;
"POST graphql") save_fields "$T/graphql.txt" ;;
"PATCH "*/pulls/7) save_fields "$T/pr.txt" ;;
"POST "*/pulls)
  [ "$s" != pr-error ] || fail "HTTP 422: no pull request"
  save_fields "$T/pr.txt"
  reply '{"number":8,"html_url":"https://example.invalid/pull/8"}'
  ;;
*) fail "unexpected $method $ep" ;;
esac
EOF
}

# the signing key and identity the fake verifies
fixture() {
  SYNC_SIGNING_KEY="$(cat "$T/key")"
  export SYNC_SIGNING_KEY SYNC_COMMITTER_NAME=Sync SYNC_COMMITTER_EMAIL=sync@example.invalid
}

test_opens_a_pull_request_for_what_differs() {
  fixture
  t_run env GH_TOKEN=t SOURCE_SHA=abc123 "$SCRIPTS/go.sh" sync-remote a
  t_rc 0
  t_out "owner/a main: protected" "a: new.sh differs" "a: opened pull request #8"
  t_no_out "same.txt differs" "b:"
  t_eq "$(jq -c '.tree' "$T/tree.json")" \
    "[{\"path\":\"new.sh\",\"mode\":\"100755\",\"type\":\"blob\",\"sha\":\"$(git hash-object "$T/tree/files/new.sh")\"}]" "the new tree"
  t_eq "$(jq -r .base_tree "$T/tree.json")" tree1 "the base tree"
  t_eq "$(jq -c '[.message, .tree, .parents]' "$T/commit.json")" \
    '["[CI-SYNC] Update shared files\n\nSource: abc123","tree2",["head1"]]' "the commit"
  t_eq "$(jq -c '[.author, .committer] | map([.name, .email]) | unique' "$T/commit.json")" \
    '[["Sync","sync@example.invalid"]]' "the commit's author and committer"
  # the signature covers the commit object as it is without one
  jq -j '
    def who: "\(.name) <\(.email)> \(.date | fromdate) +0000";
    "tree \(.tree)\nparent \(.parents[0])\nauthor \(.author | who)\ncommitter \(.committer | who)\n\n\(.message)"' \
    "$T/commit.json" >"$T/payload"
  jq -r .signature "$T/commit.json" >"$T/sig"
  printf 'sync@example.invalid namespaces="git" %s\n' "$(cat "$T/key.pub")" >"$T/allowed"
  ssh-keygen -Y verify -f "$T/allowed" -I sync@example.invalid -n git -s "$T/sig" <"$T/payload" >/dev/null 2>&1 ||
    t_fail "the signature does not verify against the unsigned commit"
  t_logged '^POST repos/owner/a/git/refs$'
  t_file "$T/ref.txt" "$(printf 'ref=refs/heads/ci-sync\nsha=%s' "$(cat "$T/commit.sha")")"
  # shellcheck disable=SC2016 # literal text
  t_in "$T/pr.txt" 'title=[CI-SYNC] Update shared files' head=ci-sync base=dev draft=true '- `new.sh`'
}

test_moves_the_branch_and_updates_an_open_pull_request() {
  fixture
  t_run env GH_TOKEN=t SCENARIO=pr-open "$SCRIPTS/go.sh" sync-remote a
  t_rc 0
  t_out "a: updated pull request #7"
  t_logged '^PATCH repos/owner/a/pulls/7$'
  # marked ready: back to draft before the branch moves
  t_in "$T/graphql.txt" id=PR_7 convertPullRequestToDraft
  t_eq "$(grep -n -E '^(POST graphql|POST repos/owner/a/git/refs)$' "$GH_LOG" | cut -d' ' -f2)" \
    "graphql"$'\n'"repos/owner/a/git/refs" "draft before the branch"
  : >"$GH_LOG"
  t_run env GH_TOKEN=t SCENARIO=pr-draft "$SCRIPTS/go.sh" sync-remote a
  t_rc 0
  t_out "a: updated pull request #7"
  t_not_logged graphql
  : >"$GH_LOG"
  echo '[]' >"$T/listing.json"
  t_run env GH_TOKEN=t SCENARIO=branch-exists "$SCRIPTS/go.sh" sync-remote b
  t_rc 0
  t_logged '^PATCH repos/owner/b/git/refs/heads/ci-sync$'
  t_in "$T/ref.txt" force=true
}

test_refuses_an_unknown_target_before_writing() {
  fixture
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote a nope
  t_rc 1
  t_out "repos/ has no target nope"
  t_not_logged .
}

test_source_sha_defaults_to_this_tree_head() {
  fixture
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote a
  t_rc 0
  t_in "$T/commit.json" 'Source: unknown'
  t_git "$T/tree" init -q
  t_git "$T/tree" commit -q --allow-empty -m tree
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote a
  t_in "$T/commit.json" "Source: $(git -C "$T/tree" rev-parse HEAD)"
}

test_dry_run_reports_and_writes_nothing() {
  fixture
  t_run env GH_TOKEN=t SCENARIO=unprotected "$SCRIPTS/go.sh" sync-remote --dry-run
  t_rc 0
  t_out "a: new.sh differs" "b: in line with files/"
  t_not_logged '^(POST|PATCH) '
  t_not_logged 'rules/branches'
}

test_drift_fails_a_target_differing_with_no_pull_request_open() {
  fixture
  local md="$T/summary.md"
  t_run env GH_TOKEN=t SCENARIO=unprotected GITHUB_STEP_SUMMARY="$md" "$SCRIPTS/go.sh" sync-remote --drift
  t_rc 1
  t_out "a: differs from files/ with no sync pull request open" "b: in line with files/" \
    "::error title=drift::a: differs from files/ with no sync pull request open"
  t_not_logged '^(POST|PATCH) '
  t_not_logged 'rules/branches'
  # shellcheck disable=SC2016 # literal text
  t_in "$md" '## Sync (drift check)' "Drifted on \`dev\`, with no sync pull request open:" '- `new.sh`'
  : >"$md"
  t_run env GH_TOKEN=t SCENARIO=pr-open GITHUB_STEP_SUMMARY="$md" "$SCRIPTS/go.sh" sync-remote --drift
  t_rc 0
  t_out "a: differs; sync pull request #7 is open"
  t_no_out "::error"
  t_in "$md" "Differs on \`dev\`; pull request [#7](https://example.invalid/pull/7) is open:"
}

test_an_unprotected_target_gets_nothing_and_the_others_sync() {
  fixture
  echo '[]' >"$T/listing.json"
  t_run env GH_TOKEN=t SCENARIO=unprotected-a "$SCRIPTS/go.sh" sync-remote
  t_rc 1
  t_out "a: branch protection failed the check; nothing was written" \
    "::error title=sync a::sync failed" "b: opened pull request #8"
  t_not_logged '^(POST|PATCH) repos/owner/a/'
  t_logged '^POST repos/owner/b/pulls$'
}

test_writes_each_target_with_its_own_token() {
  fixture
  echo '[]' >"$T/listing.json"
  t_run env SYNC_TOKEN_B=tb "$SCRIPTS/go.sh" sync-remote
  t_rc 1
  t_out "no token: SYNC_TOKEN_A is not set" "::error title=sync a::sync failed" "b: opened pull request #8"
  t_eq "$(cut -d' ' -f1 "$T/tokens.log" | sort -u)" tb "the tokens used"
  t_not_logged 'repos/owner/a/'
}

test_a_failed_call_stops_that_target_alone() {
  fixture
  t_run env GH_TOKEN=t SCENARIO=tree-error "$SCRIPTS/go.sh" sync-remote
  t_rc 1
  t_out "::error title=sync a::sync failed, see the lines above" "b: in line with files/"
  t_not_logged 'git/commits$|git/refs|pulls'
}

# fails_target <scenario> <target> <text> [not logged] - the scenario fails the
# target, printing <text> and making no call matching <not logged>
fails_target() {
  : >"$GH_LOG"
  t_run env GH_TOKEN=t SCENARIO="$1" "$SCRIPTS/go.sh" sync-remote "$2"
  t_rc 1
  t_out "$3"
  [ -z "${4:-}" ] || t_not_logged "$4"
}

test_a_bent_answer_fails_the_target() {
  fixture
  fails_target bad-commit a "the commit came back as 1111111111111111111111111111111111111111, not the" 'git/refs|pulls'
  fails_target unverified a "GitHub did not verify the commit's signature: no_user" 'git/refs|pulls'
  fails_target bad-blob a "came back as 0000000000000000000000000000000000000000" 'git/trees$'
  fails_target truncated b "b: the tree listing of main is truncated"
  fails_target head-error a "repos/owner/a/git/ref/heads/dev: gh: HTTP 403: no head" 'POST'
  fails_target listing-error a "git/trees/tree1?recursive=1: gh: HTTP 403: no listing" 'POST'
  fails_target commit-error a "repos/owner/a/git/commits: gh: HTTP 422: no commit" 'git/refs|pulls'
  fails_target pulls-error a "state=open: gh: HTTP 403: no pulls" 'git/refs'
  fails_target pr-error a "repos/owner/a/pulls: gh: HTTP 422: no pull request"
  : >"$GH_LOG"
  t_run env GH_TOKEN=t SCENARIO=pulls-error "$SCRIPTS/go.sh" sync-remote --drift a
  t_rc 1
  t_out "state=open: gh: HTTP 403: no pulls" "::error title=sync a::sync failed"
}

# a template that cannot render, a file it cannot read and a config with a
# problem each stop the run before any call
test_a_tree_it_cannot_render_writes_nothing() {
  fixture
  printf '# shared:if x\n' | t_shared broken.txt
  t_target a dev same.txt new.sh broken.txt
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote a
  t_rc 1
  t_out "files/broken.txt:1: block never closed by a shared:endif" "::error title=sync a::"
  t_not_logged '^(POST|PATCH) '
  # write-only, so rm at cleanup does not ask about a write-protected file
  chmod 200 "$T/tree/files/same.txt"
  : >"$GH_LOG"
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote b
  t_rc 1
  t_out "rows: open $T/tree/files/same.txt: permission denied"
  t_not_logged .
  # a path with values of its own is first read when it renders
  printf '[templates."same.txt"]\nk = "v"\n' | t_toml b
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote b
  t_rc 1
  t_out "render: open $T/tree/files/same.txt: permission denied" "::error title=sync b::"
  t_target b main missing.txt
  : >"$GH_LOG"
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote b
  t_rc 1
  t_out "repos/b.toml: missing.txt is listed but files/missing.txt does not exist"
  t_not_logged .
}

# a summary it cannot open fails the run before any target; one it cannot
# write fails the run too, once the targets are through
test_a_job_summary_it_cannot_write_fails() {
  fixture
  t_run env GH_TOKEN=t GITHUB_STEP_SUMMARY="$T/none/summary.md" "$SCRIPTS/go.sh" sync-remote a
  t_rc 1
  t_out "the job summary: open $T/none/summary.md: no such file or directory"
  t_not_logged .
  t_run env GH_TOKEN=t GITHUB_STEP_SUMMARY=/dev/full "$SCRIPTS/go.sh" sync-remote --dry-run
  t_rc 1
  t_out "the job summary: write /dev/full: no space left on device" "a: new.sh differs"
}

# no folder for the key, and an ssh-keygen that will not sign
test_a_key_it_cannot_keep_or_sign_with_writes_nothing() {
  fixture
  local real
  real="$(command -v ssh-keygen)"
  # built first, since go itself needs TMPDIR, and run as go.sh runs it
  "$SCRIPTS/go.sh" --build sync-remote
  t_run env GH_TOKEN=t TMPDIR="$T/nowhere" "${CI_GO_BIN:-$REPO_DIR/local/bin}/sync-remote" a
  t_rc 1
  t_out "the signing key: stat $T/nowhere: no such file or directory"
  t_not_logged .
  t_fake ssh-keygen <<EOF
#!/usr/bin/env bash
case " \$* " in *" -Y sign "*) exit 1 ;; esac
exec "$real" "\$@"
EOF
  t_run env GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote a
  t_rc 1
  t_out "ssh-keygen did not sign the commit: exit status 1"
  t_not_logged '^(POST|PATCH) .*(git/commits|git/refs|pulls)'
}

test_writes_nothing_without_a_signing_key_and_identity() {
  fixture
  local var
  for var in SYNC_SIGNING_KEY SYNC_COMMITTER_NAME SYNC_COMMITTER_EMAIL; do
    t_run env -u "$var" GH_TOKEN=t "$SCRIPTS/go.sh" sync-remote
    t_rc 1
    t_out "$var is not set; the sync commits are signed"
  done
  ssh-keygen -q -t ed25519 -N secret -f "$T/locked"
  t_run env GH_TOKEN=t SYNC_SIGNING_KEY="$(cat "$T/locked")" "$SCRIPTS/go.sh" sync-remote
  t_rc 1
  t_out "SYNC_SIGNING_KEY is not an unencrypted OpenSSH private key"
  t_not_logged .
}

test_writes_a_section_per_target_to_the_job_summary() {
  fixture
  local md="$T/summary.md"
  t_run env GH_TOKEN=t SOURCE_SHA=abc123 GITHUB_STEP_SUMMARY="$md" GITHUB_REPOSITORY=owner/shared \
    "$SCRIPTS/go.sh" sync-remote
  t_rc 0
  t_file "$md" - <<'EOF'
## Sync

Source commit [`abc123`](https://github.com/owner/shared/commit/abc123).

### a

Pull request [#8](https://example.invalid/pull/8) into `dev` opened:

- `new.sh`

### b

In line with `files/`.

EOF
  : >"$md"
  t_run env GH_TOKEN=t SCENARIO=pr-open GITHUB_STEP_SUMMARY="$md" "$SCRIPTS/go.sh" sync-remote a
  t_rc 0
  t_out "a: updated pull request #7"
  # a bare sha outside Actions
  t_in "$md" 'Source commit `' "Pull request [#7](https://example.invalid/pull/7) into \`dev\` updated:"
  : >"$md"
  t_run env GH_TOKEN=t GITHUB_STEP_SUMMARY="$md" "$SCRIPTS/go.sh" sync-remote --dry-run a
  t_rc 0
  # shellcheck disable=SC2016 # literal text
  t_in "$md" '## Sync (dry run)' "Differs on \`dev\`; nothing written:" '- `new.sh`'
  : >"$md"
  t_run env GH_TOKEN=t SCENARIO=tree-error GITHUB_STEP_SUMMARY="$md" "$SCRIPTS/go.sh" sync-remote a
  t_rc 1
  t_in "$md" 'Failed; nothing written. See the log.'
  t_not_in "$md" 'Pull request'
}

t_main
