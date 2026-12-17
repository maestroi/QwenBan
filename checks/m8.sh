#!/bin/sh
# M8 (flicker): playing never clears the whole screen — one clear at
# entry, then in-place redraws. Records a pty session of level 1 with
# four moves and a quit; the recording must hold at most two
# \e[2J sequences (the entry clear; two allowed as slack).
cd "$(dirname "$0")/.." || exit 1
go build -o qwenban . || exit 1

out=/tmp/opencode/ux-flicker.txt
rm -f "$out"
(sleep 0.5; printf 'wwww'; sleep 1; printf 'q') |
  timeout 10 script -q -c './qwenban --level 1' "$out" >/dev/null 2>&1

test -s "$out" || { echo "m8: no recording" >&2; exit 1; }
n=$(grep -o "$(printf '\033\\[2J')" "$out" | wc -l)
if [ "$n" -gt 2 ]; then
  echo "m8: $n full-screen clears, want at most 2" >&2
  exit 1
fi
echo "m8: OK ($n clears)"