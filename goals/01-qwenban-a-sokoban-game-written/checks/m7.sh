#!/bin/sh
# M7 — Solve flow: the known level-1 solution (reused from checks/m6.sh, where
# it was derived by BFS over the pinned puzzle 0 rows and headless-confirmed)
# solves headlessly (last line "solved", exit 0); in the TUI the status becomes
# the exact GOAL.md line "Solved in 23 moves, 15 pushes. Enter: next level"
# (counters confirmed), Enter starts level 2 ("Level 2/100"), q exits 0.
set -eu
cd "$(dirname "$0")/.."
# TUI twin (typed): in the TUI u/r are undo/restart and d is right, so the
# solution is typed as WASD (same string as checks/m6.sh).
SOLUTION="wwwwsssdwwwwdsdwawaaasd"
# Headless twin: headless parses l u r d only (checks/m6.sh comment).
SOLUTION_LURLD="uuuudddruuuurdrulullldr"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

[ -n "$SOLUTION" ] && [ -n "$SOLUTION_LURLD" ] || { echo "M7 FAIL: level-1 solutions not recorded yet"; exit 1; }
go build -o "$TMP/qb" . || { echo "M7 FAIL: go build"; exit 1; }

out="$("$TMP/qb" --headless --level 1 --moves "$SOLUTION_LURLD" 2>&1)" && rc=0 || rc=$?
[ "$rc" -eq 0 ] || { echo "M7 FAIL: headless solution exit $rc, want 0"; exit 1; }
last=$(printf '%s\n' "$out" | tail -1)
[ "$last" = "solved" ] || { echo "M7 FAIL: headless last line is '$last', want 'solved'"; exit 1; }

cat > "$TMP/play.txt" <<EOF
wait 15s 100
key Enter
expect Level 1/100
type $SOLUTION
expect Solved in 23 moves, 15 pushes. Enter: next level
key Enter
expect Level 2/100  moves 0  pushes 0
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M7 FAIL: openloop play steps failed"; exit 1; }
echo "M7 OK"
