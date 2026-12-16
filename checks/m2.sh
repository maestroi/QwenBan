#!/bin/sh
# M2 — Solve a tiny level: qwenban solve level.xsb prints one line of l u r d
# (upper case = push), exit 0; an unsolvable file prints "no solution", exit 1;
# the solver is the program's own code (go.mod requires nothing beyond
# golang.org/x/term and its x/sys); the known level-1 solution in lower case
# still plays headless.
set -e
cd "$(dirname "$0")/.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

fail() { echo "FAIL: $1"; exit 1; }

d=$(mktemp -d)
trap 'rm -f qwenban; rm -rf "$d"' EXIT

# Wiki example (GOAL.md): ##### / #@$.# / ##### — solved by the right push R.
printf '#####\n#@$.#\n#####\n' > "$d/wiki.xsb"
rc=0
out=$(./qwenban solve "$d/wiki.xsb" 2>&1) || rc=$?
[ "$rc" -eq 0 ] || fail "solve wiki exit $rc, want 0"
[ "$out" = "R" ] || fail "solve wiki printed: $out"

# Unsolvable: the box sits in a dead corner.
printf '######\n#$   #\n#@  .#\n######\n' > "$d/dead.xsb"
rc=0
out=$(./qwenban solve "$d/dead.xsb" 2>&1) || rc=$?
[ "$rc" -eq 1 ] || fail "solve dead exit $rc, want 1"
[ "$out" = "no solution" ] || fail "solve dead printed: $out"

# Lower case stays a correct solution: level 1 with the known solution's
# lower case ends headless "solved".
SOL="UUUUdddrUUUURdrUlULLLdR"
LOW=$(printf '%s' "$SOL" | tr 'A-Z' 'a-z')
rc=0
out=$(./qwenban --headless --level 1 --moves "$LOW" 2>&1) || rc=$?
[ "$rc" -eq 0 ] || fail "headless lowercase exit $rc, want 0"
[ "$(printf '%s\n' "$out" | tail -n 1)" = "solved" ] || fail "headless lowercase not solved"

# The solver is our own code: go.mod gains nothing beyond golang.org/x/term.
deps=$(awk '/^require \(/{f=1;next} /^\)/{f=0} f{print $1}' go.mod | sort)
want=$(printf 'golang.org/x/sys\ngolang.org/x/term')
[ "$deps" = "$want" ] || fail "go.mod requires: $(printf '%s ' "$deps")"

echo "m2: OK"