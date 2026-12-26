#!/usr/bin/env bash
# scripts/go/near-census: groups each path's copies across the checkouts,
# skips what --min and files/ rule out, scores each copy against the largest
# group's as difflib does, with --normalize ignores the project names, and
# fails on what it cannot read.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# say-hi, sharerr-rs and zzz (no maturity rank) are checked out; nogit has no
# checkout. same.txt is shared already, solo.txt held once, gone.txt tracked
# but deleted, bin.dat binary and different in each.
fixture() {
  echo same | t_shared same.txt
  t_target say-hi dev
  t_target sharerr-rs dev
  t_target zzz dev
  t_target nogit dev
  t_checkout say-hi same.txt=same solo.txt=solo gone.txt=gone \
    diff.txt="$(printf 'a\nb\nc')" name.txt="hello say-hi"
  t_checkout sharerr-rs same.txt=same diff.txt="$(printf 'a\nB\nc')" name.txt="hello sharerr"
  t_checkout zzz diff.txt="$(printf 'a\nb\nc')"
  rm "$T/say-hi/gone.txt"
  printf '\377\000' >"$T/say-hi/bin.dat"
  printf '\376\001' >"$T/sharerr-rs/bin.dat"
  t_git "$T/say-hi" add bin.dat
  t_git "$T/sharerr-rs" add bin.dat
}

census() {
  t_run "$SCRIPTS/go.sh" near-census "$@"
}

test_scores_each_copy_against_the_largest_group() {
  fixture
  census
  t_rc 0
  t_file "$T/out" - <<'EOF'
bin.dat
  5d98346  say-hi  [reference, 1 lines]
  b3edade  sharerr-rs  [binary]
diff.txt
  de98044  say-hi zzz  [reference, 3 lines]
  7be73ce  sharerr-rs  [1 lines differ of 3, ratio 0.67]
name.txt
  52340e8  say-hi  [reference, 1 lines]
  44f8593  sharerr-rs  [1 lines differ of 1, ratio 0.00]
EOF
}

test_normalize_all_min_and_named_repos() {
  fixture
  census --normalize --all --min 2 "$T" sharerr-rs say-hi nogit
  t_rc 0
  # names folded, name.txt is one group; bin.dat, not text, is compared as it is
  t_file "$T/out" - <<'EOF'
bin.dat
  da33e41  say-hi  [reference, 1 lines]
  1b6dae7  sharerr-rs  [binary]
diff.txt
  3ca69e8  say-hi  [reference, 3 lines]
  6c693ec  sharerr-rs  [1 lines differ of 3, ratio 0.67]
name.txt
  ed533ff  say-hi sharerr-rs  [reference, 1 lines]
same.txt (files/)
  2c985b1  say-hi sharerr-rs  [reference, 1 lines]
EOF
  census --min 3
  t_rc 0
  t_file "$T/out" "$(printf 'diff.txt\n  de98044  say-hi zzz  [reference, 3 lines]\n  7be73ce  sharerr-rs  [1 lines differ of 3, ratio 0.67]')"
}

test_normalize_folds_every_target_and_short_form() {
  t_target say-hi dev
  t_target zzz dev
  t_checkout say-hi a.txt="hello say_hi" b.txt="hello sayhi"
  t_checkout zzz a.txt="hello zzz" b.txt="hello ZZZ"
  census --normalize
  t_rc 0
  t_file "$T/out" - <<'EOF'
a.txt
  ed533ff  say-hi zzz  [reference, 1 lines]
b.txt
  ed533ff  say-hi zzz  [reference, 1 lines]
EOF
}

# Lines end as Python's str.splitlines ends them, \r\n as one break and \v
# among the rest; the reference's own count takes \n, \r and \r\n alone.
# Past the reference, groups sort by their holders.
test_three_groups_and_every_line_break() {
  t_target say-hi dev
  t_target sharerr-rs dev
  t_target zzz dev
  t_checkout say-hi
  t_checkout sharerr-rs
  t_checkout zzz
  printf 'a\nb\nc\nd\ne\n' >"$T/say-hi/f.txt"
  printf 'a\r\nb\r\nc\r\nd\r\ne\r\n' >"$T/sharerr-rs/f.txt"
  printf 'x\nb\nc\ny\ne\vz\n' >"$T/zzz/f.txt"
  printf 'one\r\ntwo\rthree' >"$T/say-hi/g.txt"
  printf 'one\ntwo\nfour' >"$T/zzz/g.txt"
  # the larger group is the reference, though say-hi ranks first
  echo x >"$T/say-hi/h.txt"
  echo y >"$T/sharerr-rs/h.txt"
  echo y >"$T/zzz/h.txt"
  t_git "$T/say-hi" add f.txt g.txt h.txt
  t_git "$T/sharerr-rs" -c core.autocrlf=false add f.txt h.txt
  t_git "$T/zzz" add f.txt g.txt h.txt
  census
  t_rc 0
  t_file "$T/out" - <<'EOF'
f.txt
  9405325  say-hi  [reference, 5 lines]
  4da167c  sharerr-rs  [0 lines differ of 5, ratio 1.00]
  7648829  zzz  [3 lines differ of 6, ratio 0.55]
g.txt
  20edb3b  say-hi  [reference, 3 lines]
  4d849ed  zzz  [1 lines differ of 3, ratio 0.67]
h.txt
  975fbec  sharerr-rs zzz  [reference, 1 lines]
  587be6b  say-hi  [1 lines differ of 1, ratio 0.00]
EOF
}

test_a_checkout_or_copy_it_cannot_read_fails() {
  t_target say-hi dev
  t_target zzz dev
  t_checkout say-hi a.txt=x
  mkdir -p "$T/zzz/.git"
  census
  t_rc 1
  t_out "$T/zzz: git ls-files: exit status 128: fatal: not a git repository"
  rm -r "$T/zzz"
  t_checkout zzz a.txt=y
  # write-only, so rm at cleanup does not ask about a write-protected file
  chmod 200 "$T/zzz/a.txt"
  census
  t_rc 1
  t_out "open $T/zzz/a.txt: permission denied"
  CI_SHARED_DIR="$T/none" t_run "$SCRIPTS/go.sh" near-census
  t_rc 1
  t_out "open $T/none/repos: no such file or directory"
}

test_refuses_a_min_with_no_count() {
  census --min
  t_rc 2
  t_out '--min takes a count' 'usage: near-census'
  census --min x
  t_rc 2
  t_out '--min takes a count: strconv.Atoi: parsing "x": invalid syntax'
}

test_a_stream_that_cannot_be_written_fails() {
  fixture
  T_RC=0
  "$SCRIPTS/go.sh" near-census >/dev/full 2>"$T/out" || T_RC=$?
  t_rc 1
  t_out 'stdout: write /dev/stdout: no space left on device'
}

t_main
