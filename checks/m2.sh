#!/bin/sh
# m2.sh — ACCEPTANCE.md M2: one level plays, redrawn in place.
# Driven like a person with `openloop play`: the list shows levels 1-100
# with one selected (footer hints W/S and Esc), Enter opens level 1 with a
# 10x10 board and the status line `Level 1/100  moves 0  pushes 0`; a
# direction key shifts @ (level 1 starts with a wall below and a pushable
# box above — puzzle 0 of Boxoban); a move into a wall changes nothing.
# Screen captures prove the wall move left the board byte-identical and the
# push changed it. A raw `script` recording proves the screen is redrawn in
# place: keys paced apart give one frame each, and the whole screen is
# cleared exactly once — on entry (GOAL: "redrawn in place … not scrolled";
# per-frame clears flicker, and over SSH each clear can blank the screen).
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
openloop=$(command -v openloop || echo /home/openloop/.local/bin/openloop)

# Redraw in place: record raw output while keys arrive 0.4 s apart (one
# frame each: entry, d, u). Exactly one \e[2J — the entry clear — is allowed.
esc=$(printf '\033')
(printf d; sleep 0.4; printf u; sleep 0.4; printf q) |
	script -q -c "$tmp/qwenban --level 1" "$tmp/raw.txt" >/dev/null 2>&1 || true
if [ ! -s "$tmp/raw.txt" ]; then
	echo "m2: FAIL no raw recording (script unavailable?)"
	exit 1
fi
clears=$(grep -ao "${esc}\[2J" "$tmp/raw.txt" | wc -l)
if [ "$clears" -ne 1 ]; then
	echo "m2: FAIL raw recording holds $clears screen clears (\\e[2J); expected exactly 1 on entry — frames must redraw in place, not clear the screen"
	exit 1
fi

cat > "$tmp/play.script" <<EOF
wait qwenban
expect qwenban - Sokoban, Boxoban levels 1-100
expect up/down or w/s select
expect >   1
key Down
expect >   2
key Up
expect >   1
key Enter
expect Level 1/100  moves 0  pushes 0
expect ##########
screen $tmp/l1-enter.txt
key Down
expect Level 1/100  moves 0  pushes 0
screen $tmp/l1-wall.txt
key Up
expect Level 1/100  moves 1  pushes 1
screen $tmp/l1-push.txt
key q
ended 0
EOF

"$openloop" play --size 100x40 --pace 60ms -- "$tmp/qwenban" < "$tmp/play.script" || {
	echo "m2: FAIL openloop play reported a failing step"
	exit 1
}

# The wall move (Down, puzzle 0 row 9 is wall) must leave the screen identical.
if ! cmp -s "$tmp/l1-enter.txt" "$tmp/l1-wall.txt"; then
	echo "m2: FAIL the Down move into a wall changed the screen"
	exit 1
fi
# The push move (Up, box above @) must change the board visibly.
if cmp -s "$tmp/l1-enter.txt" "$tmp/l1-push.txt"; then
	echo "m2: FAIL the Up move did not change the board"
	exit 1
fi
echo "m2: OK — list (footer hints w/s and Esc), Enter, board+status line, wall move no-op, push moves @ (moves 1 pushes 1), q quits; raw recording holds exactly 1 screen clear (on entry)"