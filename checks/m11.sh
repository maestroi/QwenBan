#!/bin/sh
# M4: qwenban play opens any level file: the Wiki example (one push to
# the solved status) and a 20x10 eight-box level (twenty-two moves,
# eight pushes) both play through play to their solved status.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '#####\n#@$.#\n#####\n' > "$tmp/w.xsb"
{
	printf '%s\n' '####################'
	printf '%s\n' '#                  #'
	printf '%s\n' '#                  #'
	printf '%s\n' '#                  #'
	printf '%s\n' '# @                #'
	printf '%s\n' '# $$$$$$$$         #'
	printf '%s\n' '# ........         #'
	printf '%s\n' '#                  #'
	printf '%s\n' '#                  #'
	printf '%s\n' '####################'
} > "$tmp/big.xsb"
{
	echo "wait 10s w.xsb - level list"
	echo "key Enter"
	echo "wait 10s Level 1/1  moves 0  pushes 0"
	echo "key Right"
	echo "wait 10s Solved in 1 moves, 1 pushes. Enter: next level"
	echo "key q"
	echo "ended 10s 0"
} > "$tmp/s1"
openloop play -- env XDG_DATA_HOME="$tmp/xdg" ./qwenban play "$tmp/w.xsb" < "$tmp/s1"
{
	echo "wait 10s big.xsb - level list"
	echo "key Enter"
	echo "wait 10s Level 1/1  moves 0  pushes 0"
	echo "key Down"
	i=1
	while [ "$i" -le 7 ]; do
		echo "key Up"
		echo "key Right"
		echo "key Down"
		i=$((i + 1))
	done
	echo "wait 10s Solved in 22 moves, 8 pushes. Enter: next level"
	echo "key q"
	echo "ended 10s 0"
} > "$tmp/s2"
openloop play -- env XDG_DATA_HOME="$tmp/xdg" ./qwenban play "$tmp/big.xsb" < "$tmp/s2"
echo "m11: ok"