#!/bin/sh
# m5: solve and advance — typing the level-1 solution (as arrow/WASD keys,
# the way a person plays it) shows "Solved in M moves, P pushes. Enter: next
# level"; Enter starts level 2; undo/restart still work after solving.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
OPENLOOP=${OPENLOOP:-$HOME/.local/bin/openloop}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
sol=$(head -1 testdata/solutions.txt)
moves=${#sol}
pushes=$(printf '%s' "$sol" | tr -cd 'ULRD' | wc -c | tr -d ' ')
{
	echo "wait 30s qwenban"
	echo "key Enter"
	echo "wait 30s Level 1/100  moves 0  pushes 0"
	i=0
	while [ $i -lt $moves ]; do
		c=$(printf '%s' "$sol" | cut -c$((i + 1)))
		case $c in
		u | U) k=Up ;;
		d | D) k=Down ;;
		l | L) k=Left ;;
		r | R) k=Right ;;
		*)
			echo "m5 FAIL: solution letter $c is not l/u/r/d"
			exit 1
			;;
		esac
		echo "key $k"
		i=$((i + 1))
	done
	cat <<EOF
wait 30s Solved in $moves moves, $pushes pushes. Enter: next level
expect ###    * #
expect ## *    *#
expect ##### ####
key Enter
wait 30s Level 2/100  moves 0  pushes 0
expect ###.#   .#
expect # \$ .. \$ #
expect #@\$    \$##
key u
expect Level 2/100  moves 0  pushes 0
key r
expect Level 2/100  moves 0  pushes 0
key q
ended
EOF
} > "$tmp/script"
if "$OPENLOOP" play -- "$tmp/qwenban" < "$tmp/script"; then
	echo "m5 OK: solved level 1 ($moves moves, $pushes pushes), Enter -> level 2, undo/restart work"
	exit 0
fi
echo "m5 FAIL: openloop play steps failed"
exit 1