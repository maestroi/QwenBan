#!/bin/sh
# m1.sh — ACCEPTANCE.md M1: build prints version.
# `go build -o qwenban .` produces a binary; `./qwenban --version` prints
# one version line. Judged from the product: build it, run it.
# Expected value is documented: GOAL.md "This goal ends with version 0.1.0",
# so a plain build prints exactly `qwenban 0.1.0` on one line.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"

go build -o "$tmp/qwenban" . || { echo "m1: FAIL go build failed"; exit 1; }
[ -x "$tmp/qwenban" ] || { echo "m1: FAIL no binary produced"; exit 1; }

rc=0
out=$("$tmp/qwenban" --version 2>&1) || rc=$?
lines=$(printf '%s\n' "$out" | grep -c '' || true)
if [ "$rc" -ne 0 ] || [ "$lines" -ne 1 ] || [ "$out" != "qwenban 0.1.0" ]; then
	echo "m1: FAIL --version: exit $rc, $lines line(s), got '$out', want exit 0, one line 'qwenban 0.1.0'"
	exit 1
fi
echo "m1: OK — binary built, --version prints one line: $out"