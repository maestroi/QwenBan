#!/bin/sh
# M7: the first ten puzzles of both Boxoban sets solve in seconds and
# every printed solution replays to solved: built-ins through the
# headless level (puzzle N is level N+1), hard puzzles through the
# headless file replay. The hard file is fetched from the pinned URL
# in REFERENCES.md.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
hard_url=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/hard/000.txt
curl -fsSL "$hard_url" -o "$tmp/hard000.txt" || { echo "m14: cannot fetch the hard set"; exit 1; }
puzzle() {
	awk -v want="; $2" '$0 == want { f = 1; next } f && NF { print; c++; if (c == 10) exit }' "$1"
}
i=0
while [ "$i" -lt 10 ]; do
	puzzle levels/data/000.txt "$i" > "$tmp/b$i.xsb"
	puzzle "$tmp/hard000.txt" "$i" > "$tmp/h$i.xsb"
	i=$((i + 1))
done
i=0
while [ "$i" -lt 10 ]; do
	start=$(date +%s)
	if sol=$(./qwenban solve "$tmp/b$i.xsb"); then rc=0; else rc=$?; fi
	[ "$rc" -eq 0 ] || { echo "m14: built-in $i: solve exit $rc"; exit 1; }
	elapsed=$(( $(date +%s) - start ))
	[ "$elapsed" -lt 5 ] || { echo "m14: built-in $i solve took ${elapsed}s"; exit 1; }
	[ "$(./qwenban --headless --level $((i + 1)) --moves "$sol" | tail -n 1)" = "solved" ] || { echo "m14: built-in $i: solution does not replay"; exit 1; }
	start=$(date +%s)
	if sol=$(./qwenban solve "$tmp/h$i.xsb"); then rc=0; else rc=$?; fi
	[ "$rc" -eq 0 ] || { echo "m14: hard $i: solve exit $rc"; exit 1; }
	elapsed=$(( $(date +%s) - start ))
	[ "$elapsed" -lt 5 ] || { echo "m14: hard $i solve took ${elapsed}s"; exit 1; }
	[ "$(./qwenban --headless --file "$tmp/h$i.xsb" --level 1 --moves "$sol" | tail -n 1)" = "solved" ] || { echo "m14: hard $i: solution does not replay"; exit 1; }
	i=$((i + 1))
done
echo "m14: ok"