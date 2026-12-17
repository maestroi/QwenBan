#!/bin/sh
# g2m5 (M5): plays your own files — qwenban play levels.xsb opens a
# level list titled by the file name, numbered from 1, played like the
# built-ins: the Wiki example plays and solves to "solved"; a 20x10
# eight-box file plays; a Boxoban file (; N headers) lists the same way.
# Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
WORK=$(dirname "$BIN")
OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

printf '#####\n#@$.#\n#####\n' > "$WORK/wiki.xsb"
cat > "$WORK/eight.xsb" <<'EOF'
####################
#                  #
# $ $ $ $ . . . .  #
#                  #
#  @               #
#                  #
# . . . . $ $ $ $  #
#                  #
#                  #
####################
EOF
sed -n '1,35p' levels/boxoban000.txt > "$WORK/boxoban3.xsb"

# The Wiki example: list titled by the file name, played, solved.
"$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/wiki.xsb" <<'EOF'
wait qwenban — wiki.xsb levels 1-1
expect >   1
key Enter
expect Level 1/1  moves 0  pushes 0
expect #@$.#
key Right
expect Solved in 1 moves, 1 pushes. Enter: next level
key q
ended
EOF
echo "g2m5: wiki.xsb listed by file name, played, solved"

# The 20x10 eight-box level plays; its solution replays to solved.
"$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/eight.xsb" <<'EOF'
wait qwenban — eight.xsb levels 1-1
expect >   1
key Enter
expect Level 1/1  moves 0  pushes 0
expect ####################
expect # $ $ $ $ . . . .  #
key q
ended
EOF
sol=$("$BIN" solve "$WORK/eight.xsb") || { echo "g2m5: FAIL: solve eight.xsb"; exit 1; }
out=$("$BIN" --headless --file "$WORK/eight.xsb" --level 1 --moves "$sol") || { echo "g2m5: FAIL: replay"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "g2m5: FAIL: eight.xsb replay not solved"; exit 1; }
echo "g2m5: eight.xsb (20x10, eight boxes) plays and its solution replays solved"

# A Boxoban file (; N headers) lists the same way.
"$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/boxoban3.xsb" <<'EOF'
wait qwenban — boxoban3.xsb levels 1-3
expect >   1
expect   3
key Down Down
expect >   3
key Enter
expect Level 3/3  moves 0  pushes 0
expect ##########
key q
ended
EOF
echo "g2m5: boxoban3.xsb (; N headers) lists 1-3 and plays level 3"
echo "g2m5: OK"