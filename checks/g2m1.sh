#!/bin/sh
# g2-M1: the old game is unharmed — verify.sh passes, the built-in list,
# board, status line, push, undo and headless mode all behave as in 0.1.0.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)

./verify.sh | grep -q 'verify: OK' || { echo "g2m1: verify.sh failed"; exit 1; }

go build -o qwenban . || { echo "g2m1: build failed"; exit 1; }

./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n1 | grep -qx solved \
	|| { echo "g2m1: headless level 1 not solved"; exit 1; }
./qwenban --headless --level 1 --moves "" | tail -n1 | grep -qx "not solved" \
	|| { echo "g2m1: headless untouched level 1 wrong"; exit 1; }

printf '%s\n' \
	'wait qwenban' \
	'expect levels 1-100' \
	'expect   1' \
	'key Enter' \
	'wait Level 1/100  moves 0  pushes 0' \
	'expect #####@####' \
	'key w' \
	'expect Level 1/100  moves 1  pushes 1' \
	'expect #####$$###' \
	'key u' \
	'expect Level 1/100  moves 0  pushes 0' \
	'key q' \
	'ended 0' \
	| "$OL" play -- ./qwenban || { echo "g2m1: openloop play failed"; exit 1; }

echo "g2m1: OK"