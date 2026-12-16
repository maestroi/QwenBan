#!/bin/sh
# m6: hint key leads to win — on built-in level 1, h names the first push
# of the committed solution (row 8, column 6 up); after every push of the
# committed solution h still shows a hint; a box pushed into a dead corner
# (Up Up Up Right Down) makes h say "no solution from here: u undo, r
# restart"; u then h leads on again.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
OPENLOOP=${OPENLOOP:-$HOME/.local/bin/openloop}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
sol=$(head -1 testdata/solutions.txt)
last=$(( ${#sol} - 1 ))
moves=${#sol}
pushes=$(printf '%s' "$sol" | tr -cd 'ULRD' | wc -c | tr -d ' ')
{
	echo "wait 30s qwenban"
	echo "key Enter"
	echo "wait 30s Level 1/100  moves 0  pushes 0"
	echo "key h"
	echo "expect hint: push the box at row 8, column 6 up"
	i=0
	while [ $i -le $last ]; do
		c=$(printf '%s' "$sol" | cut -c$((i + 1)))
		case $c in
		u | U) k=Up ;;
		d | D) k=Down ;;
		l | L) k=Left ;;
		r | R) k=Right ;;
		*)
			echo "m6 FAIL: solution letter $c is not l/u/r/d"
			exit 1
			;;
		esac
		echo "key $k"
		case $c in
		[ULRD])
			if [ $i -lt $last ]; then
				echo "key h"
				echo "expect hint: push the box at row"
			fi
			;;
		esac
		i=$((i + 1))
	done
	echo "wait 30s Solved in $moves moves, $pushes pushes. Enter: next level"
	echo "key q"
	echo "ended"
} > "$tmp/run1"
"$OPENLOOP" play -- "$tmp/qwenban" < "$tmp/run1" || {
	echo "m6 FAIL: run 1 (h after every push, then solved)"
	exit 1
}
{
	echo "wait 30s qwenban"
	echo "key Enter"
	echo "wait 30s Level 1/100  moves 0  pushes 0"
	echo "key Up"
	echo "key Up"
	echo "key Up"
	echo "key Right"
	echo "key Down"
	echo "key h"
	echo "expect no solution from here: u undo, r restart"
	echo "key u"
	echo "key h"
	echo "expect hint: push the box at row"
	echo "key q"
	echo "ended"
} > "$tmp/run2"
"$OPENLOOP" play -- "$tmp/qwenban" < "$tmp/run2" || {
	echo "m6 FAIL: run 2 (dead position message, u, hint again)"
	exit 1
}
echo "m6 OK: h leads push by push to the solve; dead corner -> message; u -> hint again"