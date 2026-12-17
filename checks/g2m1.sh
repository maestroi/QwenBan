#!/bin/sh
# g2m1 (M1): the old game still works — go build -o qwenban . succeeds;
# --version prints a version; --headless --level 1 --moves '' prints
# puzzle 0's rows and "not solved", exit 0; bad --level and unknown
# flags give a one-line error, exit 1, no panic; and every existing
# check checks/m1.sh…m8.sh still passes.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" . || { echo "g2m1: FAIL: go build -o qwenban ."; exit 1; }
out=$("$BIN" --version) || { echo "g2m1: FAIL: --version exit $?"; exit 1; }
case $out in
qwenban\ *[0-9]*) ;;
*) echo "g2m1: FAIL: --version printed '$out'"; exit 1 ;;
esac
echo "g2m1: go build ok; --version -> $out"

# Puzzle 0 of the embedded file (line 1 is the "; 0" header).
sed -n '2,11p' levels/boxoban000.txt > "$(dirname "$BIN")/puzzle0.txt"
rc=0
out=$("$BIN" --headless --level 1 --moves '') || rc=$?
[ "$rc" = 0 ] || { echo "g2m1: FAIL: headless exit $rc"; exit 1; }
got=$(printf '%s\n' "$out" | head -10)
want=$(cat "$(dirname "$BIN")/puzzle0.txt")
[ "$got" = "$want" ] || { echo "g2m1: FAIL: headless board differs from puzzle 0"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -1)" = "not solved" ] || { echo "g2m1: FAIL: no 'not solved'"; exit 1; }
echo "g2m1: --headless --level 1 --moves '' -> puzzle 0's rows + not solved, exit 0"

for arg in "--level 101" "--level 0" "--level abc" "--bogus"; do
	rc=0
	out=$("$BIN" $arg 2>&1) || rc=$?
	[ "$rc" = 1 ] || { echo "g2m1: FAIL: $arg exit $rc, want 1"; exit 1; }
	case $out in
	*panic*) echo "g2m1: FAIL: $arg panicked: $out"; exit 1 ;;
	esac
	lines=$(printf '%s\n' "$out" | wc -l)
	[ "$lines" = 1 ] || { echo "g2m1: FAIL: $arg printed $lines lines: $out"; exit 1; }
	echo "g2m1: $arg -> exit 1, one line: $out"
done

# Every existing check still passes.
for i in 1 2 3 4 5 6 7 8; do
	if ! sh "checks/m$i.sh" > "$(dirname "$BIN")/m$i.out" 2>&1; then
		echo "g2m1: FAIL: checks/m$i.sh failed:"
		tail -5 "$(dirname "$BIN")/m$i.out"
		exit 1
	fi
	echo "g2m1: checks/m$i.sh passes"
done
echo "g2m1: OK"