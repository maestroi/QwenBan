#!/bin/sh
# s5 (M5): hints lead to solution: a fresh level's h marks the box and
# names the push; after a wrong push h still names a push that leads to
# the solution (the replay below follows it to solved); a box in a
# corner shows the dead-end message, and u clears it.
cd "$(dirname "$0")/.." || exit 1
status=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go build -o qwenban . || exit 1

# Fresh level: the hint names the first push of the known solution.
openloop play --size 100x40 -- ./qwenban --level 1 <<'PLAY'
wait Level 1/100  moves 0  pushes 0
key h
wait hint: push the box at row 8, column 6 up
key q
ended
PLAY
[ $? -eq 0 ] || status=1

# After a wrong push the hint still leads to a solution: the box gets
# pushed right (wrong: the goal is left), h names the push back, and
# following the hints push by push solves the level.
printf '##########\n#@       #\n#  . $   #\n##########\n' > "$tmp/mid.xsb"
openloop play --size 100x40 -- ./qwenban play "$tmp/mid.xsb" <<'PLAY'
wait levels 1-1
key Enter
wait Level 1/1  moves 0  pushes 0
key Right Right Right Down Right
wait moves 5  pushes 1
key h
wait hint: push the box at row 3, column 7 left
key Up Right Right Down
key Left
wait moves 10  pushes 2
key h
absent no solution from here: u undo, r restart
key Left Left
wait Solved in 12 moves, 4 pushes. Enter: next level
key q
ended
PLAY
[ $? -eq 0 ] || status=1

# A box pushed into a corner: the dead-end message.
printf '#######\n#@$ . #\n#     #\n#######\n' > "$tmp/dead.xsb"
openloop play --size 100x40 -- ./qwenban play "$tmp/dead.xsb" <<'PLAY'
wait levels 1-1
key Enter
key Right Right Right
key h
wait no solution from here: u undo, r restart
key u
absent no solution from here: u undo, r restart
key q
ended
PLAY
[ $? -eq 0 ] || status=1

rm -f qwenban
exit $status