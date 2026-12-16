#!/bin/sh
# M2 (0.2.0): hard puzzles solve fast — the first ten unfiltered and the
# first ten hard Boxoban puzzles each solve in their own .xsb file (timed,
# each well under a minute); the ten unfiltered solutions replay through
# the built-in levels (headless); each hard solution replayed on its
# puzzle ends solved (TUI, arrow keys generated from the solution).
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .

# keys_for SOLUTION: one openloop play key line per solution letter
# (the TUI moves with arrows; the letters' case is the game's own).
keys_for() {
	i=0
	while [ "$i" -lt "${#1}" ]; do
		c=$(printf '%s' "$1" | cut -c$((i + 1)) | tr 'A-Z' 'a-z')
		case "$c" in
		l) echo "key Left" ;;
		u) echo "key Up" ;;
		r) echo "key Right" ;;
		d) echo "key Down" ;;
		*) echo "g2-m2: bad letter $c"; exit 1 ;;
		esac
		i=$((i + 1))
	done
}

# The unfiltered ten: solve (timed) and replay through the built-ins.
for n in 1 2 3 4 5 6 7 8 9 10; do
	nn=$(printf '%02d' "$n")
	start=$(date +%s)
	sol=$(./qwenban solve "testdata/unfiltered-$nn.xsb") ||
		{ echo "g2-m2: unfiltered-$nn: solve failed"; exit 1; }
	secs=$(( $(date +%s) - start ))
	[ "$secs" -lt 60 ] || { echo "g2-m2: unfiltered-$nn took ${secs}s"; exit 1; }
	last=$(./qwenban --headless --level "$n" --moves "$sol" | tail -1)
	[ "$last" = "solved" ] || { echo "g2-m2: unfiltered-$nn replay: $last"; exit 1; }
done

# The hard ten: solve (timed) and replay each on its puzzle in the TUI.
xdg=$(mktemp -d)
script=$(mktemp)
for nn in 01 02 03 04 05 06 07 08 09 10; do
	start=$(date +%s)
	sol=$(./qwenban solve "testdata/hard-$nn.xsb") ||
		{ echo "g2-m2: hard-$nn: solve failed"; exit 1; }
	secs=$(( $(date +%s) - start ))
	[ "$secs" -lt 60 ] || { echo "g2-m2: hard-$nn took ${secs}s"; exit 1; }
	{
		echo "wait qwenban - Sokoban: hard-$nn.xsb levels 1-1"
		echo "key Enter"
		echo "wait Level 1/1  moves 0  pushes 0"
		keys_for "$sol"
		echo "wait Solved in"
		echo "key q"
		echo "ended 0"
	} >"$script"
	openloop play --timeout 120s -- env XDG_DATA_HOME="$xdg" \
		./qwenban play "testdata/hard-$nn.xsb" <"$script" ||
		{ echo "g2-m2: hard-$nn replay did not solve"; exit 1; }
done
rm -rf "$xdg" "$script"

echo "g2-m2: OK"