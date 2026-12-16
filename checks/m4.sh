#!/bin/sh
# m4: playable from the list — qwenban shows levels 1-100; arrows/W-S select,
# Enter starts the selected level; the level-1 board matches Boxoban puzzle
# 0; an arrow moves the player (a push, with counters); u undoes; r restarts;
# q quits cleanly.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
OPENLOOP=${OPENLOOP:-$HOME/.local/bin/openloop}
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
{
	echo "wait 30s qwenban"
	echo "expect   1/100"
	echo "key Enter"
	echo "wait 30s Level 1/100  moves 0  pushes 0"
	cat <<'EOF'
expect ###    . #
expect ## .   $.#
expect ##    .$ #
expect #####@####
key Up
expect #####$$###
expect #####@ ###
expect Level 1/100  moves 1  pushes 1
key u
expect #####$ ###
expect #####@####
expect Level 1/100  moves 0  pushes 0
key r
expect Level 1/100  moves 0  pushes 0
EOF
	# back to the list, selection scrolls: 30 Downs reach level 31
	echo "key Escape"
	printf 'key'
	i=0
	while [ $i -lt 30 ]; do
		printf ' Down'
		i=$((i + 1))
	done
	printf '\nexpect 31/100\nkey Enter\nwait 30s Level 31/100  moves 0  pushes 0\nkey q\nended\n'
} > "$tmp/script"
if "$OPENLOOP" play -- "$tmp/qwenban" < "$tmp/script"; then
	echo "m4 OK: list -> level 1 board = puzzle 0, arrow push, undo, restart, scroll, quit"
	exit 0
fi
echo "m4 FAIL: openloop play steps failed"
exit 1