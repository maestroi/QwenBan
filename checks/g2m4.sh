#!/bin/sh
# g2m4 (M4): the hint key leads to the win — in play, h marks the box
# to push next on the board (H) and the status line names the push
# (`hint: push the box at row R, column C <dir>`, rows/columns from 1);
# the named push equals the first push of `qwenban solve` on the same
# board; after the player's own moves and after a wrong push h still
# leads to a solution if one exists; a dead position prints
# `no solution from here: u undo, r restart`. Driven with openloop play.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
WORK=$(dirname "$BIN")
OPENLOOP=/home/openloop/.local/bin/openloop
[ -x "$OPENLOOP" ] || OPENLOOP=$(command -v openloop)

# Files: the Wiki example, a wrong push that stays solvable, a dead box.
printf '#####\n#@$.#\n#####\n' > "$WORK/wiki.xsb"
printf '#######\n#  .  #\n# $   #\n#  @  #\n#     #\n#######\n' > "$WORK/wrongpush.xsb"
printf '####\n#$ #\n#@.#\n####\n' > "$WORK/dead.xsb"

# The hint must equal the first push of the solver on the same board:
# solve prints R (push right), the only box is row 2, column 3.
sol=$("$BIN" solve "$WORK/wiki.xsb")
[ "$sol" = "R" ] || { echo "g2m4: FAIL: solve wiki -> '$sol', want R"; exit 1; }
case $sol in
[Rr]) want="hint: push the box at row 2, column 3 right" ;;
*) echo "g2m4: FAIL: unexpected first push $sol"; exit 1 ;;
esac

"$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/wiki.xsb" <<EOF
wait qwenban — wiki.xsb levels 1-1
key Enter
expect Level 1/1  moves 0  pushes 0
key h
expect $want
expect #@H.#
key q
ended
EOF
echo "g2m4: wiki level: h names the push solve prints (row 2, column 3 right) and marks the box H"

# Built-in level 1: the solver's first push on puzzle 0 is U (push the
# box above the player up): row 8, column 6, and the board marks it.
"$OPENLOOP" play --size 100x40 -- "$BIN" --level 1 <<EOF
wait Level 1/100  moves 0  pushes 0
key h
expect hint: push the box at row 8, column 6 up
expect #####H ###
key q
ended
EOF
echo "g2m4: built-in level 1: h names row 8, column 6 up (the solver's first push) and marks it"

# After the player's own moves and after a wrong push, h still leads.
"$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/wrongpush.xsb" <<'EOF'
wait qwenban — wrongpush.xsb levels 1-1
key Enter
expect Level 1/1  moves 0  pushes 0
key h
expect hint: push the box at row 3, column 3 up
key Left Left Up Right
expect Level 1/1  moves 4  pushes 1
key h
expect hint: push the box at row 3, column 4 up
expect # @H  #
key u
expect Level 1/1  moves 3  pushes 0
key h
expect hint: push the box at row 3, column 3 up
key q
ended
EOF
echo "g2m4: after own moves and a wrong push (undone), h still names a push"

# A dead position: the box is walled in on a corner.
"$OPENLOOP" play --size 100x40 -- "$BIN" play "$WORK/dead.xsb" <<'EOF'
wait qwenban — dead.xsb levels 1-1
key Enter
expect Level 1/1  moves 0  pushes 0
key h
expect no solution from here: u undo, r restart
key q
ended
EOF
echo "g2m4: dead position prints 'no solution from here: u undo, r restart'"
echo "g2m4: OK"