#!/bin/sh
# M4: levels match the Boxoban file — every built-in level N is puzzle
# N-1 of the pinned unfiltered/test/000.txt (commit 78011d8), row for
# row, four boxes and four goals each. The pinned file is fetched from
# the REFERENCES.md URL (the /tmp/opencode/boxoban cache is the
# fallback); each level's initial board comes from
# --headless --level N --moves ''.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .

CACHE=/tmp/opencode/boxoban
PINNED=$CACHE/pinned-000.txt
mkdir -p "$CACHE"
URL='https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt'
if ! curl -sSfL --max-time 60 -o "$PINNED" "$URL" 2>/dev/null; then
	if [ -f "$CACHE/000.txt" ]; then
		cp "$CACHE/000.txt" "$PINNED"
	else
		echo "m4: FAIL: cannot fetch the pinned 000.txt"
		exit 1
	fi
fi

n=0
while [ $n -lt 100 ]; do
	awk -v want="; $n" '
	  $0 == want { inside = 1; next }
	  inside {
	    if ($0 ~ /^[#@$*.+ ]+$/) { print; count++; if (count == 10) exit }
	    else exit
	  }
	' "$PINNED" > "$CACHE/puzzle$n.txt"
	got=$("$BIN" --headless --level $((n + 1)) --moves '' | head -10)
	want=$(cat "$CACHE/puzzle$n.txt")
	if [ "$got" != "$want" ]; then
		echo "m4: FAIL: level $((n + 1)) rows differ from puzzle $n"
		exit 1
	fi
	boxes=$(tr -cd '$*' < "$CACHE/puzzle$n.txt" | wc -c)
	goals=$(tr -cd '.*+' < "$CACHE/puzzle$n.txt" | wc -c)
	if [ "$boxes" != 4 ] || [ "$goals" != 4 ]; then
		echo "m4: FAIL: puzzle $n: $boxes boxes $goals goals, want 4 and 4"
		exit 1
	fi
	n=$((n + 1))
done
echo "m4: all 100 levels match puzzles 0-99 of the pinned 000.txt row for row, four boxes and four goals each"
echo "m4: OK"