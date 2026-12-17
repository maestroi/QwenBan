#!/bin/sh
# M4: Level list, cursor back — ./qwenban shows levels 1 to 100, arrows
# or W/S move a selection, Enter starts it, q or Esc quits and leaves
# the terminal exactly as before (openloop play's ended step: the shell
# answers after the game exits). Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

"$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait Boxoban levels 1-100
expect >   1
expect   100
key Down
expect >   2
key w
expect >   1
key Down Down
expect >   3
key Enter
expect Level 3/100  moves 0  pushes 0
key Escape
expect >   3
key q
ended
EOF
echo "m4: list 1-100, arrows/W move selection, Enter starts, Esc back, q quits, shell answers"

"$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait Boxoban levels 1-100
expect >   1
key Escape
ended
EOF
echo "m4: Esc from the list quits, shell answers"
echo "m4: OK"