#!/bin/sh
# M2: the level list opens with levels 1-100; Down selects level 2,
# Enter starts it, Esc returns to the list, q quits and the screen after
# quitting equals the screen before the game ran. The game starts a
# second late so the pre-run screen can be captured first.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
{
	echo "screen $tmp/pre.txt"
	echo "wait 10s qwenban - level list"
	# A tall window shows the whole list: levels 1 and 100 both visible.
	echo "expect 1"
	echo "expect 100"
	echo "key Down"
	echo "key Enter"
	echo "wait 10s Level 2/100  moves 0  pushes 0"
	echo "key Escape"
	echo "wait 10s qwenban - level list"
	echo "key q"
	echo "ended 10s 0"
	echo "screen $tmp/post.txt"
} > "$tmp/script"
openloop play --size 80x120 -- sh -c "sleep 1; exec ./qwenban" < "$tmp/script"

# Quitting restores the pre-run screen: its lines are back on screen,
# contiguously, after the game exited (the play tool may append its own
# shell-echo lines below).
if ! awk 'NR == FNR { a[FNR] = $0; n = FNR; next }
	  { b[FNR] = $0; m = FNR }
	  END {
	    for (i = 1; i <= m - n + 1; i++) {
	      ok = 1
	      for (j = 0; j < n; j++) if (a[j + 1] != b[i + j]) { ok = 0; break }
	      if (ok) exit 0
	    }
	    exit 1
	  }' "$tmp/pre.txt" "$tmp/post.txt"; then
	echo "m2: screen after q does not show the pre-run screen:"
	openloop firstdiff "$tmp/pre.txt" "$tmp/post.txt" 8 || true
	exit 1
fi

echo "m2: ok"