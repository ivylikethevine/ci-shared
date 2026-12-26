#!/usr/bin/env bash
# scripts/go.sh: builds a program and runs it for its own status, over this
# checkout unless the caller names a tree; --build runs nothing; a name that
# is no program is refused.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

test_runs_a_program_over_this_checkout() {
  unset CI_SHARED_DIR
  T_RC=0
  "$SCRIPTS/go.sh" config --self >"$T/out" || T_RC=$?
  t_rc 0
  t_eq "$(jq -r .name "$T/out")" ci-shared "this repository's entry"
}

test_passes_on_the_status_and_the_arguments() {
  t_run "$SCRIPTS/go.sh" config --nosuch
  t_rc 2
  t_out "usage: CI_SHARED_DIR=DIR config [--self]"
}

test_build_runs_nothing() {
  export CI_GO_BIN="$T/gobin"
  t_run "$SCRIPTS/go.sh" --build config
  t_rc 0
  t_file "$T/out" ""
  [ -x "$T/gobin/config" ] || t_fail "no binary in CI_GO_BIN"
}

test_refuses_a_name_that_is_no_program() {
  local name
  for name in "" nosuch ../go/config .; do
    t_run "$SCRIPTS/go.sh" "$name"
    t_rc 2
    t_out "usage: scripts/go.sh [--build] NAME [ARG...]"
  done
}

t_main
