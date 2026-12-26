#!/usr/bin/env bash
# Builds one of this repository's Go programs, scripts/go/NAME, and runs it
# with the ARGs, for its own exit status, which `go run` turns into 1.
#
#   scripts/go.sh NAME [ARG...]
#   scripts/go.sh --build NAME     builds it and runs nothing
#
# The binary goes into local/bin, or CI_GO_BIN (the tests'), and go rebuilds it
# only when its source changed. CI_SHARED_DIR, the tree the program reads, is
# this checkout unless the caller set it. Needs go, at go.mod's version or
# newer; the modules go.sum pins come through the Go proxy once.
set -euo pipefail

repo="$(cd -P "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
build_only=0
if [ "${1:-}" = --build ]; then
  build_only=1
  shift
fi
name="${1:-}"
case $name in
"" | */* | .*) name=- ;;
esac
if [ ! -f "$repo/scripts/go/$name/main.go" ]; then
  echo "usage: scripts/go.sh [--build] NAME [ARG...], NAME a folder of scripts/go/" >&2
  exit 2
fi
shift

bin="${CI_GO_BIN:-$repo/local/bin}"
mkdir -p "$bin"
# local: the go on PATH, never another toolchain fetched in its place
GOTOOLCHAIN=local go -C "$repo/scripts" build -buildvcs=false -o "$bin/$name" "./go/$name"
[ "$build_only" = 0 ] || exit 0
CI_SHARED_DIR="${CI_SHARED_DIR:-$repo}" exec "$bin/$name" "$@"
