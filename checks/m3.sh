#!/bin/sh
# M3 (MVP): headless play — --headless --level 1 --moves '' prints puzzle
# 0's rows and "not solved"; the solution ends "solved", exit 0; a
# blocked move changes nothing; --moves x gives one line of error,
# exit 1, no panic.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

# Puzzle 0 of the embedded Boxoban file (line 1 is the "; 0" header).
sed -n '2,11p' levels/boxoban000.txt > "$(dirname "$BIN")/puzzle0.txt"

out=$("$BIN" --headless --level 1 --moves '')
rc=$?
[ "$rc" = 0 ] || { echo "m3: FAIL: headless exit $rc"; exit 1; }
got=$(printf '%s\n' "$out" | head -10)
want=$(cat "$(dirname "$BIN")/puzzle0.txt")
[ "$got" = "$want" ] || { echo "m3: FAIL: initial board differs from puzzle 0"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -1)" = "not solved" ] || { echo "m3: FAIL: no 'not solved'"; exit 1; }
echo "m3: --headless --level 1 --moves '' -> puzzle 0's rows + not solved, exit 0"

out=$("$BIN" --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR')
rc=$?
[ "$rc" = 0 ] || { echo "m3: FAIL: solution run exit $rc"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "m3: FAIL: solution did not end solved"; exit 1; }
boxes=$(printf '%s\n' "$out" | head -10 | tr -cd '*' | wc -c)
[ "$boxes" = 4 ] || { echo "m3: FAIL: $boxes boxes on goals, want 4"; exit 1; }
echo "m3: solution UUUUdddrUUUURdrUlULLLdR -> four * + solved, exit 0"

out=$("$BIN" --headless --level 1 --moves d)
[ "$(printf '%s\n' "$out" | head -10)" = "$want" ] || { echo "m3: FAIL: blocked move changed the board"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -1)" = "not solved" ] || { echo "m3: FAIL: blocked move ended solved"; exit 1; }
echo "m3: --moves d (blocked) -> board unchanged + not solved"

if out=$("$BIN" --headless --level 1 --moves x 2>&1); then
	echo "m3: FAIL: bad letter accepted"; exit 1
fi
rc=$?
[ "$rc" = 1 ] || { echo "m3: FAIL: bad letter exit $rc, want 1"; exit 1; }
case $out in *panic*) echo "m3: FAIL: bad letter panicked"; exit 1 ;; esac
lines=$(printf '%s\n' "$out" | wc -l)
[ "$lines" = 1 ] || { echo "m3: FAIL: bad letter printed $lines lines"; exit 1; }
echo "m3: --moves x -> exit 1, one line: $out"
echo "m3: OK"