#!/bin/sh
# g2m2 (M2): solves a single puzzle — puzzle 0 written alone to a .xsb
# file, qwenban solve prints one line of only l/u/r/d letters (upper
# case = push), exit 0; replaying it with --headless --level 1 --moves
# <solution> ends "solved"; a deliberately unsolvable file (box walled
# in by #) prints "no solution", exit 1.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

# The fixture is puzzle 0 of the embedded Boxoban file, alone (its
# "; 0" header plus the ten board rows).
sed -n '2,11p' levels/boxoban000.txt > "$(dirname "$BIN")/puzzle0.txt"
tail -n 10 testdata/unfiltered-p0.xsb > "$(dirname "$BIN")/fixture0.txt"
if ! diff -q "$(dirname "$BIN")/puzzle0.txt" "$(dirname "$BIN")/fixture0.txt" > /dev/null; then
	echo "g2m2: FAIL: testdata/unfiltered-p0.xsb is not puzzle 0's rows"
	exit 1
fi

sol=$("$BIN" solve testdata/unfiltered-p0.xsb) || { echo "g2m2: FAIL: solve exit $?"; exit 1; }
bad=$(printf '%s' "$sol" | tr -cd 'LURDlurd' | wc -c)
len=$(printf '%s' "$sol" | wc -c)
[ "$bad" = "$len" ] || { echo "g2m2: FAIL: solution has non-move characters: $sol"; exit 1; }
printf '%s' "$sol" | grep -q '[LU]' || { echo "g2m2: FAIL: solution has no push letter"; exit 1; }
echo "g2m2: solve unfiltered-p0.xsb -> one line of move letters (${#sol} chars, pushes included)"

rc=0
out=$("$BIN" --headless --level 1 --moves "$sol") || rc=$?
[ "$rc" = 0 ] || { echo "g2m2: FAIL: replay exit $rc"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "g2m2: FAIL: replay did not end solved"; exit 1; }
echo "g2m2: replay of the solution ends solved, exit 0"

# A box walled in by # on a corner cannot reach the goal: no solution.
printf '####\n#$ #\n#@.#\n####\n' > "$(dirname "$BIN")/dead.xsb"
rc=0
out=$("$BIN" solve "$(dirname "$BIN")/dead.xsb" 2>&1) || rc=$?
[ "$rc" = 1 ] || { echo "g2m2: FAIL: dead file exit $rc, want 1"; exit 1; }
[ "$out" = "no solution" ] || { echo "g2m2: FAIL: dead file printed '$out', want 'no solution'"; exit 1; }
echo "g2m2: unsolvable file -> 'no solution', exit 1"
echo "g2m2: OK"