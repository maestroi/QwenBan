#!/bin/sh
# M2 — solve finds the push for the Wiki example (##### / #@$.# / #####):
# ./qwenban solve t.xsb prints exactly one line, "R" (push right, the value
# hand-derived in ACCEPTANCE.md), exit 0. Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M2 FAIL: go build"; exit 1; }

printf '#####\n#@$.# \n#####\n' > "$TMP/t.xsb"
out="$("$TMP/qb" solve "$TMP/t.xsb" 2>&1)" && rc=0 || rc=$?
[ "$rc" -eq 0 ] || { echo "M2 FAIL: solve exit $rc, want 0: $out"; exit 1; }
lines=$(printf '%s\n' "$out" | grep -c '[^ ]' || true)
[ "$lines" -eq 1 ] || { echo "M2 FAIL: printed $lines non-empty lines, want 1: $out"; exit 1; }
[ "$out" = "R" ] || { echo "M2 FAIL: solution is $out, want R"; exit 1; }

echo "M2 OK"
