#!/bin/sh
# s2 (M2): standard level files play: the Wiki example and a 20x10
# eight-box level, each in its own file: the list is titled by the file
# name and numbered from 1, the level plays like the built-ins and the
# Wiki example solves with one push.
cd "$(dirname "$0")/.." || exit 1
status=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go build -o qwenban . || exit 1

printf '#####\n#@$.#\n#####\n' > "$tmp/l.xsb"
cat > "$tmp/big.sok" <<'EOF'
####################
#                  #
#  $  $  $  $      #
#                  #
#   .  .  .  .     #
#                  #
#  $  $  $  $      #
#                  #
#   .  .  .  .  @  #
####################
EOF
printf '#####\n#@$.#\n#####\n' > "$tmp/l.txt"

openloop play --size 100x40 -- ./qwenban play "$tmp/l.xsb" <<'PLAY'
wait qwenban - l.xsb - levels 1-1
key Enter
wait Level 1/1  moves 0  pushes 0
key Right
wait Solved in 1 moves, 1 pushes. Enter: next level
key q
ended
PLAY
[ $? -eq 0 ] || status=1

# A .txt file behaves like .xsb.
openloop play --size 100x40 -- ./qwenban play "$tmp/l.txt" <<'PLAY'
wait qwenban - l.txt - levels 1-1
key q
ended
PLAY
[ $? -eq 0 ] || status=1

# The 20x10 level: list from the file name, board 20 wide, moves count.
openloop play --size 100x40 -- ./qwenban play "$tmp/big.sok" <<'PLAY'
wait qwenban - big.sok - levels 1-1
key Enter
wait Level 1/1  moves 0  pushes 0
expect ####################
key Left
wait moves 1  pushes 0
key q
ended
PLAY
[ $? -eq 0 ] || status=1

rm -f qwenban
exit $status