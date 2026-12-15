#!/bin/sh
# M7 — h marks the next box to push and the status line reads
# "hint: push the box at row R, column C <dir>" (R,C from 1), verified against
# the level text and the first push of the solver's own solution; after a wrong
# push the status still leads (hint) or reports a dead position; after undo the
# hint is the same again; a one-key corner-dead push (found by scanning
# levels/000.txt) shows exactly "no solution from here: u undo, r restart".
# Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
PLAY=/home/openloop/.local/bin/openloop
HINT='hint: push the box at row [0-9]+, column [0-9]+ (left|right|up|down)'
DEAD='no solution from here: u undo, r restart'

[ -f levels/000.txt ] || { echo "M7 FAIL: levels/000.txt missing"; exit 1; }
awk '
	/^;/ { inlvl = ($2 == 0); next }
	inlvl && NF { print }
' levels/000.txt > "$TMP/builtin-1.xsb"

go build -o "$TMP/qb" . || { echo "M7 FAIL: go build"; exit 1; }

SOL="$(timeout 30 "$TMP/qb" solve "$TMP/builtin-1.xsb" 2>&1)" || { echo "M7 FAIL: solve builtin 1: $SOL"; exit 1; }

# Expected first push: simulate SOL over the level text until the first push.
# The box sits at (player row + dr, player col + dc): pr is 0-based, pc 1-based.
EXP="$(awk -v sol="$SOL" '
	NF { b[nr++] = $0 }
	END {
		for (r = 0; r < nr; r++)
			for (c = 1; c <= length(b[r]); c++)
				if (substr(b[r], c, 1) == "@") { pr = r; pc = c }
		for (i = 1; i <= length(sol); i++) {
			ch = substr(sol, i, 1)
			if (ch == "l" || ch == "L") { dr = 0; dc = -1; w = "left" }
			else if (ch == "u" || ch == "U") { dr = -1; dc = 0; w = "up" }
			else if (ch == "r" || ch == "R") { dr = 0; dc = 1; w = "right" }
			else if (ch == "d" || ch == "D") { dr = 1; dc = 0; w = "down" }
			else continue
			cell = substr(b[pr + dr], pc + dc, 1)
			if (cell != "$" && cell != "*") { pr += dr; pc += dc; continue }
			beyond = substr(b[pr + 2 * dr], pc + 2 * dc, 1)
			if (beyond == "#" || beyond == "$" || beyond == "*" || beyond == "") { print "SIMERR"; exit 1 }
			printf "%d %d %s\n", pr + dr + 1, pc + dc, w
			exit 0
		}
		print "SIMERR"; exit 1
	}' "$TMP/builtin-1.xsb")"
[ "$EXP" = "SIMERR" ] && { echo "M7 FAIL: cannot simulate solution"; exit 1; }

# The one-key push from level 1's start (a wrong push: not the solution's first
# push unless it coincides — either way the status must still lead or report dead).
PUSH="$(awk '
	NF { b[nr++] = $0 }
	END {
		for (r = 0; r < nr; r++)
			for (c = 1; c <= length(b[r]); c++)
				if (substr(b[r], c, 1) == "@") { pr = r; pc = c }
		if (substr(b[pr - 1], pc, 1) == "$" && substr(b[pr - 2], pc, 1) != "#" && substr(b[pr - 2], pc, 1) != "$" && substr(b[pr - 2], pc, 1) != "*" && substr(b[pr - 2], pc, 1) != "") print "Up"
		else if (substr(b[pr + 1], pc, 1) == "$" && substr(b[pr + 2], pc, 1) != "#" && substr(b[pr + 2], pc, 1) != "$" && substr(b[pr + 2], pc, 1) != "*" && substr(b[pr + 2], pc, 1) != "") print "Down"
		else if (substr(b[pr], pc - 1) == "$" && substr(b[pr], pc - 2) != "#" && substr(b[pr], pc - 2) != "$" && substr(b[pr], pc - 2) != "*" && substr(b[pr], pc - 2) != "") print "Left"
		else if (substr(b[pr], pc + 1) == "$" && substr(b[pr], pc + 2) != "#" && substr(b[pr], pc + 2) != "$" && substr(b[pr], pc + 2) != "*" && substr(b[pr], pc + 2) != "") print "Right"
		else print "NONE"
	}' "$TMP/builtin-1.xsb")"
[ "$PUSH" = "NONE" ] && { echo "M7 FAIL: no one-key push on level 1"; exit 1; }

# Fresh hint, then wrong push + undo: hint must come back identical.
{
	echo "wait 15s Level 1/100"
	echo "key h"
	echo "screen $TMP/s0.txt"
	echo "key $PUSH"
	echo "key h"
	echo "screen $TMP/s1.txt"
	echo "key u"
	echo "key h"
	echo "screen $TMP/s2.txt"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play1.txt"
$PLAY play --size 100x40 -- "$TMP/qb" --level 1 < "$TMP/play1.txt" || { echo "M7 FAIL: hint playthrough"; exit 1; }

H0="$(grep -Eo "$HINT" "$TMP/s0.txt" | head -1)"
[ -n "$H0" ] || { echo "M7 FAIL: no hint line on fresh level 1"; exit 1; }
EHR="$(echo "$EXP" | awk '{print $1}')"
EHC="$(echo "$EXP" | awk '{print $2}')"
EXPW="$(echo "$EXP" | awk '{print $3}')"
[ "$H0" = "hint: push the box at row $EHR, column $EHC $EXPW" ] || { echo "M7 FAIL: hint is [$H0], level text + solution say [hint: push the box at row $EHR, column $EHC $EXPW]"; exit 1; }
H1="$(grep -Eo "$HINT|$DEAD" "$TMP/s1.txt" | head -1)"
case "$H1" in hint:*|no\ solution*) : ;; *) echo "M7 FAIL: after wrong push, status is neither hint nor dead: $H1"; exit 1 ;; esac
H2="$(grep -Eo "$HINT" "$TMP/s2.txt" | head -1)"
[ "$H2" = "$H0" ] || { echo "M7 FAIL: hint after undo is [$H2], was [$H0]"; exit 1; }

# A one-key corner-dead push somewhere in the built-ins shows the dead message.
DD="$(awk '
	function wall(r, c) {
		if (r < 0 || r >= nr || c < 1 || c > length(b[r])) return 1
		return substr(b[r], c, 1) == "#"
	}
	function try(puzzle,   r, c, k, dr, dc, br, bc, ch) {
		for (r = 0; r < nr; r++)
			for (c = 1; c <= length(b[r]); c++)
				if (substr(b[r], c, 1) == "@") { pr = r; pc = c }
		split("-1 1 0 0", drs, " ")
		split("0 0 -1 1", dcs, " ")
		split("Up Down Left Right", ws, " ")
		for (k = 1; k <= 4; k++) {
			dr = drs[k]; dc = dcs[k]
			ch = substr(b[pr + dr], pc + dc, 1)
			if (ch != "$" && ch != "*") continue
			br = pr + 2 * dr; bc = pc + 2 * dc
			ch = substr(b[br], bc, 1)
			if (ch == "" || ch == "#" || ch == "$" || ch == "*" || ch == ".") continue
			if (wall(br - 1, bc) && wall(br, bc - 1) || wall(br - 1, bc) && wall(br, bc + 1) || wall(br + 1, bc) && wall(br, bc - 1) || wall(br + 1, bc) && wall(br, bc + 1)) {
				print puzzle + 1, ws[k]
				return
			}
		}
	}
	/^;/ {
		if (cur >= 0 && nr > 0) try(cur)
		cur = $2 + 0; nr = 0; next
	}
	NF { b[nr++] = $0 }
	END { if (cur >= 0 && nr > 0) try(cur) }
' levels/000.txt | head -1)"
[ -n "$DD" ] || { echo "M7 FAIL: no one-key corner-dead push found in levels 1-100"; exit 1; }
set -- $DD
DLVL="$1"; DKEY="$2"
{
	echo "wait 15s Level $DLVL/100"
	echo "key $DKEY"
	echo "key h"
	echo "expect $DEAD"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play2.txt"
$PLAY play --size 100x40 -- "$TMP/qb" --level "$DLVL" < "$TMP/play2.txt" || { echo "M7 FAIL: dead-position message (level $DLVL, push $DKEY)"; exit 1; }

echo "M7 OK"
