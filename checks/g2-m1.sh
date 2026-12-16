#!/bin/sh
# M1 (0.2.0): solve works — build and tests pass, the existing game is
# unchanged (version 0.2.0, headless still solves level 1), solve on the
# Wiki example prints R and exits 0, a stuck file prints no solution and
# exits 1, and the binary is not committed.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go build -o qwenban .
go test ./... >/dev/null || { echo "g2-m1: go test failed"; exit 1; }

# The existing game is unchanged.
out=$(./qwenban --version)
[ "$out" = "qwenban 0.2.0" ] || { echo "g2-m1: --version printed: $out"; exit 1; }
last=$(./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr | tail -1)
[ "$last" = "solved" ] || { echo "g2-m1: headless level 1: $last"; exit 1; }
base=$(./qwenban --headless --level 1 --moves "")
blocked=$(./qwenban --headless --level 1 --moves d)
[ "$base" = "$blocked" ] || { echo "g2-m1: blocked move changed the board"; exit 1; }

# solve on the Wiki example: the single right push, exit 0.
sol=$(./qwenban solve testdata/wiki.xsb) || { echo "g2-m1: solve wiki exited nonzero"; exit 1; }
[ "$sol" = "R" ] || { echo "g2-m1: wiki solution: $sol, want R"; exit 1; }

# solve on a stuck position: no solution, exit 1.
err=$(./qwenban solve testdata/unsolvable.xsb 2>&1) && rc=0 || rc=$?
[ "$rc" -eq 1 ] || { echo "g2-m1: unsolvable exited $rc, want 1"; exit 1; }
[ "$err" = "no solution" ] || { echo "g2-m1: unsolvable printed: $err"; exit 1; }

# The binary is not committed.
if git ls-files | grep -qx qwenban; then
	echo "g2-m1: the qwenban binary is committed"
	exit 1
fi

echo "g2-m1: OK"