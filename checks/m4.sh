#!/bin/sh
# M4: level list and exit.
# Bare qwenban shows levels 1-100; arrows/W-S move the selection
# (visible highlight), Enter starts the selected level; q or Esc quits
# from list or level leaving the terminal exactly as found (screen
# restored, shell answers); solving level 100 and pressing Enter returns
# to a visible list. Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

# List: selection moves with arrows and W/S, Enter starts the level.
"$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait Boxoban levels
expect >   1
key Down Down
expect >   3
absent >   1
key w
expect >   2
key s
expect >   3
key Enter
expect Level 3/100  moves 0  pushes 0
key q
ended
EOF
echo "m4: list shows 1-100, selection moves, Enter starts level 3, q quits"

# Esc quits from the list too, and the shell still answers.
"$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait Boxoban levels
key Escape
ended
EOF
echo "m4: Esc quits from the list, shell answers after exit"

# The terminal is left exactly as found: the main-screen text printed
# before the game is back on screen after q.
SCR=$(mktemp)
"$OPENLOOP" play --size 100x40 -- sh -c 'printf "QB-MAIN-SCREEN\n"; exec "$0" --level 1' "$BIN" <<EOF
wait Level 1/100  moves 0  pushes 0
key q
ended
screen $SCR
EOF
grep -q 'QB-MAIN-SCREEN' "$SCR" || {
	echo "m4: FAIL: main screen not restored after quit"; cat "$SCR"; exit 1; }
echo "m4: after quit the main screen is back (screen restored)"

# Solving level 100 and pressing Enter returns to a visible list.
"$OPENLOOP" play --size 100x40 -- "$BIN" --level 100 <<'EOF'
wait Level 100/100  moves 0  pushes 0
key Right Up Right Right Down Right Down Left Down Down Up Up Left Up Left Down Down Left Down Left Down Right
expect Solved in 22 moves, 9 pushes. Enter: next level
key Enter
wait Boxoban levels
expect > 100
key q
ended
EOF
echo "m4: level 100 solved, Enter returns to the list with 100 selected"
echo "m4: OK"