#!/bin/sh
# m3: Boxoban sets solve fast — the first ten puzzles of each pinned set
# (unfiltered/test/000.txt and hard/000.txt, REFERENCES.md URLs), each
# written to its own .xsb, each solved by "qwenban solve" in a few seconds,
# and every printed solution replayed on its level with
# "--headless --level 1 --moves <sol> --file" ends "solved".
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
base=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409
curl -fsSL "$base/unfiltered/test/000.txt" -o "$tmp/unf000.txt"
curl -fsSL "$base/hard/000.txt" -o "$tmp/hard000.txt"
# Each puzzle is a "; N" header, 10 rows and a blank line: 12 lines.
for set in unf hard; do
	head -120 "$tmp/$set"000.txt > "$tmp/$set-10.xsb"
	split -l 12 "$tmp/$set-10.xsb" "$tmp/$set-p"
done
n=0
for f in "$tmp"/unf-p* "$tmp"/hard-p*; do
	[ -s "$f" ] || continue
	n=$((n + 1))
	start=$(date +%s)
	sol=$("$tmp/qwenban" solve "$f") && rc=0 || rc=$?
	end=$(date +%s)
	elapsed=$((end - start))
	if [ $rc -ne 0 ] || [ "$elapsed" -gt 5 ]; then
		echo "m3 FAIL: $f: rc=$rc elapsed=${elapsed}s"
		exit 1
	fi
	last=$("$tmp/qwenban" --headless --level 1 --moves "$sol" --file "$f" | tail -1)
	if [ "$last" != "solved" ]; then
		echo "m3 FAIL: $f: replay ended '$last' (solution: $sol)"
		exit 1
	fi
done
if [ "$n" -ne 20 ]; then
	echo "m3 FAIL: tested $n puzzles; want 20"
	exit 1
fi
echo "m3 OK: 20 puzzles (first ten of each set) solved in <=5s each, every solution replays to solved"