#!/bin/sh
# g2-M2: qwenban solve on the Wiki example (##### / #@$.# / #####) prints one
# line of l u r d letters (upper case = push), exit 0, and the solution
# replays to solved.
cd "$(dirname "$0")/.." || exit 1
TMP=/tmp/opencode
mkdir -p "$TMP"

go build -o qwenban . || { echo "g2m2: build failed"; exit 1; }

printf '#####\n#@$.#\n#####\n' > "$TMP/g2m2.xsb"

sol=$(./qwenban solve "$TMP/g2m2.xsb")
rc=$?
[ $rc -eq 0 ] || { echo "g2m2: solve exit $rc, want 0"; exit 1; }
printf '%s' "$sol" | grep -qxE '[lLuUrRdD]+' || { echo "g2m2: solution %q not l u r d letters: $sol"; exit 1; }

# the printed solution, replayed on the level, ends solved
./qwenban --headless --file "$TMP/g2m2.xsb" --level 1 --moves "$sol" | tail -n1 | grep -qx solved \
	|| { echo "g2m2: solution does not replay solved"; exit 1; }

echo "g2m2: OK (solution $sol)"