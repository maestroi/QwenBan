#!/bin/sh
# s6 (M6): progress survives restart: solving a level of a played file
# marks it with a check and its best result, quitting and starting again
# shows the same marks, the data lives in $XDG_DATA_HOME/qwenban, and a
# fresh XDG_DATA_HOME starts without marks.
cd "$(dirname "$0")/.." || exit 1
status=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go build -o qwenban . || exit 1

printf '#####\n#@$.#\n#####\n' > "$tmp/l.xsb"

XDG_DATA_HOME="$tmp/xdg" openloop play --size 100x40 -- ./qwenban play "$tmp/l.xsb" <<'PLAY'
wait levels 1-1
key Enter
key Right
wait Solved in 1 moves, 1 pushes. Enter: next level
key q
ended
PLAY
[ $? -eq 0 ] || status=1

ls "$tmp/xdg/qwenban" | grep -q . || { echo "s6: no data in \$XDG_DATA_HOME/qwenban"; status=1; }

# Relaunch: the same marks, from the data directory.
XDG_DATA_HOME="$tmp/xdg" openloop play --size 100x40 -- ./qwenban play "$tmp/l.xsb" <<'PLAY'
wait levels 1-1
expect [✓   1]
expect best 1 moves
key q
ended
PLAY
[ $? -eq 0 ] || status=1

# A fresh XDG_DATA_HOME starts fresh.
XDG_DATA_HOME="$tmp/xdg2" openloop play --size 100x40 -- ./qwenban play "$tmp/l.xsb" <<'PLAY'
wait levels 1-1
absent ✓
key q
ended
PLAY
[ $? -eq 0 ] || status=1

rm -f qwenban
exit $status