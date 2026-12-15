#!/bin/sh
# M4 — the first ten unfiltered Boxoban puzzles (pinned file fetched into
# testdata/ when missing, one .xsb each) each solve in seconds: solve prints
# one non-empty line of lurd letters within 30s per puzzle. Fails until the
# milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

BASE="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409"
mkdir -p testdata
SRC="testdata/boxoban-unfiltered-000.txt"
[ -f "$SRC" ] || curl -fsS "$BASE/unfiltered/test/000.txt" -o "$SRC" || { echo "M4 FAIL: fetch $SRC"; exit 1; }

i=0
while [ "$i" -lt 10 ]; do
	awk -v want="$i" '
		/^;/ { inlvl = ($2 == want); next }
		inlvl && NF { print }
	' "$SRC" > "testdata/unfiltered-$i.xsb"
	[ "$(wc -l < "testdata/unfiltered-$i.xsb")" -eq 10 ] || { echo "M4 FAIL: puzzle $i split is not 10 rows"; exit 1; }
	i=$((i + 1))
done

go build -o "$TMP/qb" . || { echo "M4 FAIL: go build"; exit 1; }

i=0
while [ "$i" -lt 10 ]; do
	out="$(timeout 30 "$TMP/qb" solve "testdata/unfiltered-$i.xsb" 2>&1)" && rc=0 || rc=$?
	[ "$rc" -eq 0 ] || { echo "M4 FAIL: unfiltered-$i.xsb solve exit $rc (want 0 within 30s): $out"; exit 1; }
	printf '%s\n' "$out" | grep -Eq '^[lurdLURD ]+$' && [ -n "$(printf '%s' "$out" | tr -d ' ')" ] || { echo "M4 FAIL: unfiltered-$i.xsb solution not lurd letters: $out"; exit 1; }
	i=$((i + 1))
done

echo "M4 OK"
