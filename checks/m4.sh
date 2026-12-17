#!/bin/sh
# M4: the level list is playable: running ./qwenban shows levels 1-100
# with a selection; arrows/W-S move it, Enter starts the level, q quits
# and the terminal is handed back (play's ended step).
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || exit 1

openloop play --size 100x40 -- ./qwenban <<'PLAY'
wait levels 1-100
expect [  1]
key u
key r
expect [  1]
key Down
expect [ 11]
key w
expect [  1]
key s
expect [ 11]
key Enter
wait Level 11/100  moves 0  pushes 0
key q
ended
PLAY
code=$?

rm -f qwenban
exit $code