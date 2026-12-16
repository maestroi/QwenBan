#!/bin/sh
# M5 — Play your own files: qwenban play FILE opens the level list for that
# file, titled by file name, numbered from 1, and plays them like built-ins;
# a Boxoban "; N" file works the same. Driven with openloop play; exits 0
# exactly when every step passes.
set -e
cd "$(dirname "$0")/.."

go build -o qwenban .

d=$(mktemp -d)
trap 'rm -f qwenban; rm -rf "$d"' EXIT

printf '#####\n#@$.#\n#####\n' > "$d/wiki.xsb"
cat > "$d/room.xsb" <<'ROWS'
; 0
####################
#                  #
#  $  $  $  $      #
#  .  .  .  .      #
#                  #
#                  #
#  $  $  $  $      #
#  .  .  .  .      #
#         @        #
####################
ROWS

# The wiki file: title, list, board = the file's rows, one push solves it.
openloop play --size 100x40 --timeout 15s -- ./qwenban play "$d/wiki.xsb" <<'EOF'
wait 10s qwenban - wiki.xsb
expect >   1
key Enter
expect Level 1/1  moves 0  pushes 0
expect #####
expect #@$.#
key d
wait 15s Solved in 1 moves, 1 pushes. Enter: next level
key q
ended 0
type echo m5-wiki-ok
wait 10s m5-wiki-ok
EOF

# The 20x10 eight-box "; 0" file: same flow; the keys are the solver's own
# solution lowercased (upper case only marks pushes; the game's keys are plain
# WASD) transcribed l u r d -> a w s d.
SOL=$(./qwenban solve "$d/room.xsb")
KEYS=$(printf '%s' "$SOL" | tr 'A-Z' 'a-z' | tr 'lurd' 'awds')
openloop play --size 100x40 --timeout 15s -- ./qwenban play "$d/room.xsb" <<EOF
wait 10s qwenban - room.xsb
expect >   1
key Enter
expect Level 1/1  moves 0  pushes 0
expect ####################
expect #  \$  \$  \$  \$      #
type $KEYS
wait 15s Solved in
key q
ended 0
type echo m5-room-ok
wait 10s m5-room-ok
EOF

echo "m5: OK"