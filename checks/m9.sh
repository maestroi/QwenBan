#!/bin/sh
# M9 — progress persists: solving built-in level 1 (with the solver's own
# solution typed as arrow keys) marks the level ✓ with "best N moves" (N = the
# solution's length), still there after quitting and restarting; the record
# lives under $XDG_DATA_HOME/qwenban/ (set to a temp dir here), and a solved
# own-file level keeps its mark per level file. Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
PLAY=/home/openloop/.local/bin/openloop
export XDG_DATA_HOME="$TMP/xdg"

[ -f levels/000.txt ] || { echo "M9 FAIL: levels/000.txt missing"; exit 1; }
awk '
	/^;/ { inlvl = ($2 == 0); next }
	inlvl && NF { print }
' levels/000.txt > "$TMP/builtin-1.xsb"

go build -o "$TMP/qb" . || { echo "M9 FAIL: go build"; exit 1; }
SOL="$(timeout 30 "$TMP/qb" solve "$TMP/builtin-1.xsb" 2>&1)" || { echo "M9 FAIL: solve builtin 1: $SOL"; exit 1; }
N=$(printf '%s' "$SOL" | tr -d ' ' | wc -c)

# SOL letters as arrow keys: l u r d in any case (u and r are undo/restart as
# letters, so never type the solution as characters).
{
	echo "wait 15s Levels 1-100"
	echo "key Enter"
	echo "wait 15s moves 0"
	printf '%s' "$SOL" | awk '{
		for (i = 1; i <= length($0); i++) {
			c = substr($0, i, 1)
			if (c == "l" || c == "L") print "key Left"
			else if (c == "u" || c == "U") print "key Up"
			else if (c == "r" || c == "R") print "key Right"
			else if (c == "d" || c == "D") print "key Down"
		}
	}'
	echo "wait 30s Solved in"
	echo "expect Solved in $N moves"
	echo "key Escape"
	echo "expect ✓"
	echo "expect best $N moves"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play1.txt"
$PLAY --size 100x40 -- "$TMP/qb" < "$TMP/play1.txt" || { echo "M9 FAIL: solving level 1 in the TUI"; exit 1; }

# Restart: the mark survives.
{
	echo "wait 15s Levels 1-100"
	echo "expect ✓"
	echo "expect best $N moves"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play2.txt"
$PLAY --size 100x40 -- "$TMP/qb" < "$TMP/play2.txt" || { echo "M9 FAIL: progress gone after restart"; exit 1; }

ls "$TMP/xdg/qwenban" >/dev/null 2>&1 || { echo "M9 FAIL: no record under \$XDG_DATA_HOME/qwenban"; exit 1; }

# Own file: solve the Wiki example through play, its mark is kept per level file.
printf '#####\n#@$.# \n#####\n' > "$TMP/wiki.xsb"
{
	echo "wait 15s wiki.xsb"
	echo "key Enter"
	echo "wait 15s #@\$."
	echo "key Right"
	echo "wait 30s Solved"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play3.txt"
$PLAY --size 100x40 -- "$TMP/qb" play "$TMP/wiki.xsb" < "$TMP/play3.txt" || { echo "M9 FAIL: solving wiki.xsb"; exit 1; }
{
	echo "wait 15s wiki.xsb"
	echo "expect ✓"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play4.txt"
$PLAY --size 100x40 -- "$TMP/qb" play "$TMP/wiki.xsb" < "$TMP/play4.txt" || { echo "M9 FAIL: own-file progress not kept"; exit 1; }

echo "M9 OK"
