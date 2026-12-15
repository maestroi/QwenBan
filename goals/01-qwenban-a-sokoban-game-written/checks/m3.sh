#!/bin/sh
# M3 — Every level is the real puzzle: levels 1..100 equal puzzles 0..99 of the
# pinned 000.txt, row for row. Downloads the file fresh and runs the repo test that
# diffs all 100 embedded levels against it. Contract: the test TestLevelsMatchPinnedFile
# must exist, read the reference from $QWENBAN_LEVELS_FILE (unset = fail, never skip),
# and pass. Missing test / skip / fail all fail this check.
set -eu
cd "$(dirname "$0")/.."
REF_URL="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

curl -sf "$REF_URL" -o "$TMP/000.txt" || { echo "M3 FAIL: cannot fetch pinned 000.txt"; exit 1; }
QWENBAN_LEVELS_FILE="$TMP/000.txt" go test -run '^TestLevelsMatchPinnedFile$' -v . > "$TMP/out" 2>&1 || true
grep -q -- '--- PASS: TestLevelsMatchPinnedFile' "$TMP/out" || {
	echo "M3 FAIL: TestLevelsMatchPinnedFile did not run and pass:"
	tail -20 "$TMP/out"
	exit 1; }
echo "M3 OK"
