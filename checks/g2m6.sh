#!/bin/sh
# g2m6 (M6): progress survives a restart — after solving a level the
# list marks it with ✓ and its best result (`best N moves`); quitting
# and running qwenban again shows the same marks; the data lives per
# level file under $XDG_DATA_HOME/qwenban (default
# ~/.local/share/qwenban). Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
WORK=$(dirname "$BIN")
OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

# A file source under a private XDG_DATA_HOME: solve, quit, relaunch.
printf '#####\n#@$.#\n#####\n' > "$WORK/wiki.xsb"
XDGDATA="$WORK/xdg"
mkdir -p "$XDGDATA"
XDG_DATA_HOME="$XDGDATA" "$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/wiki.xsb" <<'EOF'
wait qwenban — wiki.xsb levels 1-1
key Enter
expect Level 1/1  moves 0  pushes 0
key Right
expect Solved in 1 moves, 1 pushes. Enter: next level
key q
ended
EOF
XDG_DATA_HOME="$XDGDATA" "$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/wiki.xsb" <<'EOF'
wait qwenban — wiki.xsb levels 1-1
expect >   1  ✓  best 1 moves
key q
ended
EOF
ls "$XDGDATA/qwenban/" > /dev/null || { echo "g2m6: FAIL: no data under \$XDG_DATA_HOME/qwenban"; exit 1; }
ls "$XDGDATA/qwenban/" | grep -q . || { echo "g2m6: FAIL: \$XDG_DATA_HOME/qwenban is empty"; exit 1; }
echo "g2m6: \$XDG_DATA_HOME/qwenban: solve, quit, relaunch -> ✓ best 1 moves; $(ls "$XDGDATA/qwenban/")"

# The built-in set, with the default data home ($HOME/.local/share/qwenban):
# a private HOME keeps the run self-contained while XDG_DATA_HOME stays
# unset, so Dir() falls back to the default path.
HOME_DIR="$WORK/home"
mkdir -p "$HOME_DIR"
env -u XDG_DATA_HOME HOME="$HOME_DIR" "$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait qwenban — Boxoban levels 1-100
key Enter
expect Level 1/100  moves 0  pushes 0
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect Solved in 23 moves, 15 pushes. Enter: next level
key q
ended
EOF
env -u XDG_DATA_HOME HOME="$HOME_DIR" "$OPENLOOP" play --size 100x40 -- "$BIN" <<'EOF'
wait qwenban — Boxoban levels 1-100
expect >   1  ✓  best 23 moves
key q
ended
EOF
ls "$HOME_DIR/.local/share/qwenban/" | grep -q . || { echo "g2m6: FAIL: default home data dir empty or missing"; exit 1; }
echo "g2m6: built-in level 1 marked ✓ best 23 moves after a restart; default home holds $(ls "$HOME_DIR/.local/share/qwenban/" | tr '\n' ' ')"
echo "g2m6: OK"