#!/bin/sh
# g2-M4: hard puzzles fast — the first ten puzzles of the Boxoban unfiltered
# test set and of the hard set (REFERENCES.md), each written to its own .xsb
# file, each solved in seconds not minutes; every printed solution replays to
# solved; lower case stays valid.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
BASE=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409
TMP=/tmp/opencode/g2m4
rm -rf "$TMP"
mkdir -p "$TMP"

go build -o qwenban . || { echo "g2m4: build failed"; exit 1; }

curl -sfL -o "$TMP/unfiltered.txt" "$BASE/unfiltered/test/000.txt" || { echo "g2m4: cannot fetch unfiltered set"; exit 1; }
curl -sfL -o "$TMP/hard.txt" "$BASE/hard/000.txt" || { echo "g2m4: cannot fetch hard set"; exit 1; }

# puzzle n's rows into its own file; the first ten of each set
split_puzzles() { # $1 source file, $2 prefix
	awk -v pre="$2" '
		/^; [0-9]+$/ { n = $2 + 0; on = (n < 10); next }
		on && NF { print > (pre n ".xsb") }
	' "$1"
}
split_puzzles "$TMP/unfiltered.txt" "$TMP/u"
split_puzzles "$TMP/hard.txt" "$TMP/h"
for set in u h; do
	i=0
	while [ $i -lt 10 ]; do
		[ -s "$TMP/$set$i.xsb" ] || { echo "g2m4: $set$i.xsb missing"; exit 1; }
		i=$((i + 1))
	done
done

# solve each in seconds not minutes, replay to solved
i=0
while [ $i -lt 10 ]; do
	for set in u h; do
		f="$TMP/$set$i.xsb"
		start=$(date +%s)
		sol=$(./qwenban solve "$f")
		rc=$?
		end=$(date +%s)
		elapsed=$((end - start))
		if [ $rc -ne 0 ]; then
			echo "g2m4: solve $f exit $rc"
			exit 1
		fi
		if [ $elapsed -gt 30 ]; then
			echo "g2m4: solve $f took ${elapsed}s, want seconds"
			exit 1
		fi
		printf '%s' "$sol" | grep -qxE '[lLuUrRdD]+' || { echo "g2m4: $f solution not l u r d: $sol"; exit 1; }
		./qwenban --headless --file "$f" --level 1 --moves "$sol" | tail -n1 | grep -qx solved \
			|| { echo "g2m4: $f solution does not replay solved"; exit 1; }
	done
	i=$((i + 1))
done

# lower case stays valid (the game works pushes out itself)
sol=$(./qwenban solve "$TMP/h0.xsb")
./qwenban --headless --file "$TMP/h0.xsb" --level 1 --moves "$(printf '%s' "$sol" | tr 'A-Z' 'a-z')" | tail -n1 | grep -qx solved \
	|| { echo "g2m4: lower case replay not solved"; exit 1; }

echo "g2m4: OK (20 puzzles solved and replayed)"