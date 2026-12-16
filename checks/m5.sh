#!/bin/sh
# m5 — ACCEPTANCE.md M5: headless play.
# Verified solution -> last line `solved`, exit 0; `--moves X` -> one-line
# error, exit 1; blocked move `d` -> board byte-identical to the vendored
# puzzle 0, `not solved`, exit 0.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
TMP=$(mktemp -d)

if ! out=$("$BIN" --headless --level 1 --moves urUUUUdrrululllrddrdddlUUUUlurrr 2>&1); then
  echo "m5: verified solution exited nonzero" >&2; exit 1; fi
printf '%s\n' "$out" | tail -n1 | grep -qx solved || {
  echo "m5: last line not solved" >&2; exit 1; }

rc=0
err=$("$BIN" --headless --level 1 --moves X 2>&1) || rc=$?
[ "$rc" -eq 1 ] || { echo "m5: --moves X exit $rc, want 1" >&2; exit 1; }
[ "$(printf '%s\n' "$err" | wc -l)" -eq 1 ] || {
  echo "m5: --moves X not one line: $err" >&2; exit 1; }

out=$("$BIN" --headless --level 1 --moves d)
printf '%s\n' "$out" | tail -n1 | grep -qx 'not solved' || {
  echo "m5: --moves d last line not 'not solved'" >&2; exit 1; }
printf '%s\n' "$out" | head -10 > "$TMP/d.txt"
sed -n '2,11p' levels/000.txt > "$TMP/p0.txt"
cmp "$TMP/d.txt" "$TMP/p0.txt" || {
  echo "m5: blocked move d changed the board" >&2; exit 1; }
echo "m5: OK"
