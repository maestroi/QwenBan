#!/bin/sh
# M4 — Level list screen: ./qwenban opens the alternate screen with levels 1..100;
# Down visibly moves the selection (screens differ), Up returns, Enter opens level 1
# (board row "##########" from the reference puzzle 0 is on screen), q quits with
# exit 0 and the shell still answers (terminal restored, no alt-screen residue).
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
EV="$(git rev-parse --git-dir)/openloop-evidence"; mkdir -p "$EV"

go build -o "$TMP/qb" . || { echo "M4 FAIL: go build"; exit 1; }

cat > "$TMP/play.txt" <<EOF
wait 15s 100
screen $EV/m4.txt
key Down
screen $TMP/afterdown.txt
key Up
key Enter
expect ##########
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M4 FAIL: openloop play steps failed"; exit 1; }
if cmp -s "$EV/m4.txt" "$TMP/afterdown.txt"; then
	echo "M4 FAIL: Down did not change the screen"
	exit 1
fi
echo "M4 OK"
