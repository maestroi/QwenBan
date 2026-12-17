#!/bin/sh
# g2m3 (M3): hard puzzles solved fast — the first ten puzzles of the
# pinned hard/000.txt, each written to its own .xsb (the committed
# testdata fixtures, diffed against a fresh fetch), each solve exits 0
# in a few seconds (timed), and each solution replayed on its level
# (headless --file) ends "solved".
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

# The fixtures must be the pinned hard set's puzzles 0-9.
CACHE=/tmp/opencode/boxoban-pin
mkdir -p "$CACHE"
PINNED=$CACHE/hard000.txt
URL='https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/hard/000.txt'
if [ ! -s "$PINNED" ]; then
	curl -sSfL --max-time 60 -o "$PINNED" "$URL" || { echo "g2m3: FAIL: fetch failed, no cache"; exit 1; }
fi
awk '
/^; / { n=$2; if (n<=9) { printing=1; print $0 > sprintf("'"$CACHE"'/hard-p%s.txt", n); next } else printing=0 }
printing && /^[#@$*.+ ]+$/ { print > sprintf("'"$CACHE"'/hard-p%s.txt", n) }
' "$PINNED"
for i in 0 1 2 3 4 5 6 7 8 9; do
	if ! diff -q "$CACHE/hard-p$i.txt" "testdata/hard-p$i.xsb" > /dev/null; then
		echo "g2m3: FAIL: testdata/hard-p$i.xsb differs from the pinned hard puzzle $i"
		exit 1
	fi
done
echo "g2m3: testdata/hard-p0..9.xsb = puzzles 0-9 of the pinned hard/000.txt"

total=0
for i in 0 1 2 3 4 5 6 7 8 9; do
	lv="$CACHE/hard-p$i.txt"
	start=$(date +%s.%N 2>/dev/null || date +%s)
	sol=$("$BIN" solve "$lv") || { echo "g2m3: FAIL: puzzle $i: solve exit $?"; exit 1; }
	end=$(date +%s.%N 2>/dev/null || date +%s)
	case $sol in
	*[!LURDlurd]*) echo "g2m3: FAIL: puzzle $i solution has bad characters"; exit 1 ;;
	esac
	out=$("$BIN" --headless --file "$lv" --level 1 --moves "$sol") || { echo "g2m3: FAIL: puzzle $i replay exit $?"; exit 1; }
	[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "g2m3: FAIL: puzzle $i replay not solved"; exit 1; }
	elapsed=$(awk -v s="$start" -v e="$end" 'BEGIN { printf "%.1f", e - s }')
	echo "g2m3: puzzle $i solved and replayed solved in ${elapsed}s"
	total=$(awk -v t="$total" -v e="$elapsed" 'BEGIN { printf "%.1f", t + e }')
done
awk -v t="$total" 'BEGIN { exit (t < 60) ? 0 : 1 }' || { echo "g2m3: FAIL: total solve time ${total}s"; exit 1; }
echo "g2m3: all ten solved and replayed in ${total}s total"
echo "g2m3: OK"