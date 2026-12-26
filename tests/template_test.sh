#!/usr/bin/env bash
# scripts/go/template: rows carry each template's pairs, is-template answers
# by its status, render keeps a target's blocks and spells its values, strip
# and annotate read the lock's markers, and each failure prints its reason and
# nothing on stdout.
# shellcheck disable=SC2329 # t_main calls the test_* functions by name
# shellcheck source=./lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

USAGE="usage: CI_SHARED_DIR=DIR template rows [NAME...]"

# template ARG... - the program over the tree, stdout in $T/out, stderr in $T/err
template() {
  T_RC=0
  "$SCRIPTS/go.sh" template "$@" >"$T/out" 2>"$T/err" || T_RC=$?
}

# printed <printf format> - stdout is those bytes exactly, a last newline
# included
printed() {
  # shellcheck disable=SC2059 # the format is the bytes wanted
  printf "$1" >"$T/want"
  cmp -s "$T/want" "$T/out" || t_fail "stdout holds '$(cat "$T/out")', wanted '$(cat "$T/want")'"
}

# failed <status> <text> - the call exited <status>, naming <text> on stderr
# and printing nothing
failed() {
  t_rc "$1"
  t_in "$T/err" "$2"
  [ ! -s "$T/out" ] || t_fail "stdout holds $(cat "$T/out")"
}

test_rows_carry_each_templates_pairs() {
  echo plain | t_shared plain.txt
  echo 'name __repo__' | t_shared named.txt
  printf '<!-- shared:if lang -->\nx\n<!-- shared:endif -->\n' | t_shared marked.md
  t_target b main plain.txt named.txt marked.md
  t_target a dev plain.txt named.txt
  t_toml a <<'EOF'
[values]
title = "two words"
lang = "go"
[templates."plain.txt"]
own = "x y"
EOF
  template rows
  t_rc 0
  printed 'a named.txt repo=a lang=go title=two%%20words
a plain.txt repo=a lang=go title=two%%20words own=x%%20y
b marked.md repo=b
b named.txt repo=b
b plain.txt
'
  template rows b
  t_rc 0
  printed 'b marked.md repo=b\nb named.txt repo=b\nb plain.txt\n'
  template rows b nosuch a other
  failed 1 "repos/ has no target nosuch, other"
}

test_rows_refuse_a_config_with_problems() {
  t_target a main missing.txt
  template rows
  failed 1 "repos/a.toml: missing.txt is listed but files/missing.txt does not exist"
}

# write-only, so rm at cleanup does not ask about a write-protected file
test_rows_name_a_file_they_cannot_read() {
  echo x | t_shared locked.txt
  chmod 200 "$T/tree/files/locked.txt"
  t_target a main locked.txt
  template rows
  failed 1 "rows: open $T/tree/files/locked.txt"
}

test_is_template_answers_by_its_status() {
  printf 'x\n  # shared:endif\n' | t_shared marked.txt
  echo 'a __repo__ b' | t_shared named.txt
  echo '# shared: no marker' | t_shared plain.txt
  template is-template marked.txt
  t_rc 0
  template is-template named.txt
  t_rc 0
  template is-template plain.txt
  t_rc 1
  [ ! -s "$T/err" ] || t_fail "stderr holds $(cat "$T/err")"
  template is-template missing.txt
  failed 2 "open $T/tree/files/missing.txt"
}

test_renders_a_file_as_a_target_receives_it() {
  printf '%s\n' 'keep' '# shared:if lang=go,rust' '__lang__ for __repo__: __title__' \
    '# shared:else' 'no lang' '<!-- shared:endif -->' '# shared:unless lang' 'unset' \
    '# shared:endif' | t_shared tpl.txt
  printf 'last' >>"$T/tree/files/tpl.txt"
  template render tpl.txt repo=a lang=go title=two%20words
  t_rc 0
  printed 'keep\ngo for a: two words\nlast\n'
  template render tpl.txt lang=c
  t_rc 0
  printed 'keep\nno lang\nlast\n'
  template render tpl.txt
  t_rc 0
  printed 'keep\nno lang\nunset\nlast\n'
}

test_renders_a_plain_file_as_it_is() {
  printf 'a\n\nb' | t_shared raw.txt
  template render raw.txt
  t_rc 0
  printed 'a\n\nb'
  # values make it a rendering, whose lines each end
  template render raw.txt k=v
  t_rc 0
  printed 'a\n\nb\n'
  : | t_shared empty.txt
  template render empty.txt k=v
  t_rc 0
  printed ''
}

test_render_refuses_a_bad_call() {
  echo x | t_shared a.txt
  template render a.txt novalue
  failed 2 "$USAGE"
  template render missing.txt
  failed 1 "render: open $T/tree/files/missing.txt"
  printf 'x\n# shared:else\n' | t_shared stray.txt
  template render stray.txt
  failed 1 "$T/tree/files/stray.txt:2: shared:else outside a block"
  printf '# shared:if a\n# shared:else\n# shared:else\n# shared:endif\n' | t_shared twice.txt
  template render twice.txt a=1
  failed 1 "$T/tree/files/twice.txt:3: shared:else repeated in one block"
  # an endif past the last block, though a block opens after it
  printf '# shared:if a\n# shared:endif\n<!-- shared:endif -->\n# shared:if a\n' | t_shared ended.txt
  template render ended.txt a=1
  failed 1 "$T/tree/files/ended.txt:3: shared:endif outside a block"
  # the innermost block left open is named at its opening line
  printf '# shared:if a\nx\n<!-- shared:unless b -->\ny\n# shared:endif\n# shared:if c\n' |
    t_shared open.txt
  template render open.txt a=1
  failed 1 "$T/tree/files/open.txt:6: block never closed by a shared:endif"
  printf '# shared:if a\n# shared:if b\n# shared:endif\n' | t_shared outer.txt
  template render outer.txt
  failed 1 "$T/tree/files/outer.txt:1: block never closed by a shared:endif"
}

test_strip_drops_the_comment_markers() {
  printf '# shared:if a\nx\n  # shared:endif\n<!-- shared:if a -->\n# shared:note\n' >"$T/file"
  template strip "$T/file"
  t_rc 0
  printed 'x\n<!-- shared:if a -->\n# shared:note\n'
  template strip "$T/missing"
  failed 1 "strip: open $T/missing"
}

test_annotate_wraps_each_entry_in_its_markers() {
  # a table after [tools] ends it: its keys name no tool
  printf '[tools]\n# shared:if repo=a\none = "1"\n# shared:endif\n\n[tools.two]\nversion = "1"\n\n[settings]\nthree = "1"\n' >"$T/fragment"
  printf '# head\n\n[[tools.one]]\nversion = "1"\n\n[[tools.two]]\nversion = "1"\n' >"$T/lock"
  template annotate "$T/fragment" "$T/lock"
  t_rc 0
  printed '# head\n# shared:if repo=a\n\n[[tools.one]]\nversion = "1"\n# shared:endif\n\n[[tools.two]]\nversion = "1"\n'
  template annotate "$T/missing" "$T/lock"
  failed 1 "annotate: open $T/missing"
  template annotate "$T/fragment" "$T/missing"
  failed 1 "annotate: open $T/missing"
}

test_refuses_a_call_it_does_not_take() {
  local call
  for call in "" nosuch "is-template a b" "annotate a" "strip" "render"; do
    # shellcheck disable=SC2086 # each call is its words
    template $call
    failed 2 "$USAGE"
  done
}

test_lib_helpers_fail_when_the_program_did_not_build() {
  : >"$T/plain"
  T_RC=0
  (
    # a bin folder under a file, which go.sh cannot make
    export CI_GO_BIN="$T/plain/bin"
    # shellcheck source=../scripts/lib.sh
    source "$SCRIPTS/lib.sh"
    ci_rows
  ) >"$T/out" 2>"$T/err" || T_RC=$?
  failed 2 "scripts/go/template did not build"
}

test_a_stream_that_cannot_be_written_fails() {
  echo x | t_shared a.txt
  T_RC=0
  "$SCRIPTS/go.sh" template render a.txt >/dev/full 2>"$T/err" || T_RC=$?
  t_rc 1
  t_in "$T/err" "stdout: "
  T_RC=0
  "$SCRIPTS/go.sh" template nosuch 2>/dev/full || T_RC=$?
  t_rc 1
}

t_main
