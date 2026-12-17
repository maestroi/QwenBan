#!/bin/sh
# M5: level list opens — ./qwenban shows levels 1 to 100; arrows or W/S
# move the selection; Enter starts the selected level; q or Esc quits
# and leaves the terminal as it was (the shell answers after). Driven
# with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

# arrows move the selection, Enter starts, Esc goes back to the list,
# q quits from the list and the shell answers after.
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
echo "m5: list 1-100, arrows/W move selection, Enter starts, Esc back, q quits, shell answers"

# Esc from the list also quits.
"$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait Boxoban levels 1-100
expect >   1
key Escape
ended
EOF
echo "m5: Esc from the list quits, shell answers"
echo "m5: OK"