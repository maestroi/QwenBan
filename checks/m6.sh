#!/bin/sh
# m6 — ACCEPTANCE.md M6: all levels match Boxoban.
# Level N with no moves must equal puzzle N-1 of levels/000.txt (the vendored
# copy of the pinned-commit reference) row for row, all 100 levels.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
TMP=$(mktemp -d)

fail=0
for n in $(seq 1 100); do
  "$BIN" --headless --level "$n" | head -10 > "$TMP/out"
  awk -v k=$((n - 1)) '$0 == "; " k { for (i = 1; i <= 10; i++) { getline; print }; exit }' \
    levels/000.txt > "$TMP/ref"
  cmp -s "$TMP/out" "$TMP/ref" || { echo "m6: level $n differs from puzzle $((n - 1))" >&2; fail=1; }
done
[ "$fail" -eq 0 ] || exit 1
echo "m6: OK (100/100 levels match the vendored 000.txt)"
