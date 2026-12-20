#!/bin/sh
# M3: --headless --level 1 --moves "" exits 0, prints exactly 11 lines:
# 10 rows of 10 standard characters, then "not solved".
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
"$tmp/qwenban" --headless --level 1 --moves "" >"$tmp/out" || { echo "m3: non-zero exit"; exit 1; }
[ "$(wc -l < "$tmp/out")" = 11 ] || { echo "m3: $(wc -l < "$tmp/out") lines, want 11"; exit 1; }
[ "$(tail -1 "$tmp/out")" = "not solved" ] || { echo "m3: last line: $(tail -1 "$tmp/out")"; exit 1; }
head -10 "$tmp/out" | awk 'length($0)!=10 {bad=1} {for(i=1;i<=length($0);i++) if (index("#@+$*. ", substr($0,i,1))==0) bad=1} END{exit bad}' \
    || { echo "m3: a row is not 10 standard characters"; exit 1; }
echo "m3: OK"
