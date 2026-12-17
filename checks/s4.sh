#!/bin/sh
# s4 (M4): hard Boxoban solved fast: the first ten puzzles of the
# unfiltered test file and of the hard file (both pinned as testdata),
# each written to its own .xsb, each solved in seconds not minutes and
# each solution replayed headless ends solved (built-in --level for the
# unfiltered set, --file for the hard one).
cd "$(dirname "$0")/.." || exit 1
status=0
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

go build -o qwenban . || exit 1

# Split a Boxoban file into its first ten puzzles, one .xsb each.
split_set() { # $1 = source, $2 = prefix
	awk -v d="$tmp" -v p="$2" '
		/^; / {n++; if (n > 10) exit; file = sprintf("%s/%s%d.xsb", d, p, n - 1); next}
		file != "" {print > file}
	' "$1"
}

split_set internal/levels/testdata/000.txt uu
split_set internal/levels/testdata/hard000.txt hh

# The unfiltered set replays on the built-in levels 1-10.
for i in 0 1 2 3 4 5 6 7 8 9; do
	start=$(date +%s)
	sol=$(./qwenban solve "$tmp/uu$i.xsb") || { echo "s4: solve uu$i failed"; status=1; continue; }
	last=$(./qwenban --headless --level $((i + 1)) --moves "$sol" | tail -1)
	[ "$last" = solved ] || { echo "s4: uu$i replay gave $last"; status=1; }
	end=$(date +%s)
	[ $((end - start)) -lt 10 ] || { echo "s4: uu$i took $((end - start))s"; status=1; }
done

# The hard set replays on its own file levels.
for i in 0 1 2 3 4 5 6 7 8 9; do
	start=$(date +%s)
	sol=$(./qwenban solve "$tmp/hh$i.xsb") || { echo "s4: solve hh$i failed"; status=1; continue; }
	last=$(./qwenban --headless --file "$tmp/hh$i.xsb" --level 1 --moves "$sol" | tail -1)
	[ "$last" = solved ] || { echo "s4: hh$i replay gave $last"; status=1; }
	end=$(date +%s)
	[ $((end - start)) -lt 10 ] || { echo "s4: hh$i took $((end - start))s"; status=1; }
done

rm -f qwenban
exit $status