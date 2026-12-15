#!/bin/sh
# M7 — Solve flow: the known level-1 solution (recorded below; derived in this item)
# solves headlessly (last line "solved", exit 0) and in the TUI the status becomes
# "Solved in ... Enter: next level"; Enter starts level 2 ("Level 2/100").
set -eu
cd "$(dirname "$0")/.."
SOLUTION=""   # record here, e.g. SOLUTION="uluurd"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

[ -n "$SOLUTION" ] || { echo "M7 FAIL: level-1 solution not recorded yet"; exit 1; }
go build -o "$TMP/qb" . || { echo "M7 FAIL: go build"; exit 1; }

out="$("$TMP/qb" --headless --level 1 --moves "$SOLUTION" 2>&1)" && rc=0 || rc=$?
[ "$rc" -eq 0 ] || { echo "M7 FAIL: headless solution exit $rc, want 0"; exit 1; }
last=$(printf '%s\n' "$out" | tail -1)
[ "$last" = "solved" ] || { echo "M7 FAIL: headless last line is '$last', want 'solved'"; exit 1; }

cat > "$TMP/play.txt" <<EOF
wait 15s 100
key Enter
expect Level 1/100
type $SOLUTION
expect Solved in
expect Enter: next level
key Enter
expect Level 2/100
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M7 FAIL: openloop play steps failed"; exit 1; }
echo "M7 OK"
