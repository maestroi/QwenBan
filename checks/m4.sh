#!/bin/sh
# M4 — Level list screen, tightened (DIRECTION 2026-12-15): the list shows levels
# 1-100 with a selection marker on level 1; Down moves it (marker on 2, screen
# differs), Up returns it (marker back on 1, screen identical); Enter opens level 1:
# all 10 board rows match puzzle 0 of the pinned 000.txt fetched fresh (reference,
# not our output) plus the exact status "Level 1/100  moves 0  pushes 0"; q exits 0
# and the shell still answers (terminal restored, no alt-screen residue).
set -eu
cd "$(dirname "$0")/.."
REF_URL="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
EV="$(git rev-parse --git-dir)/openloop-evidence"; mkdir -p "$EV"

go build -o "$TMP/qb" . || { echo "M4 FAIL: go build"; exit 1; }
curl -sf "$REF_URL" -o "$TMP/000.txt" || { echo "M4 FAIL: cannot fetch pinned 000.txt"; exit 1; }
awk '/^;[[:space:]]*[0-9]+/{p=($2==0);next} p&&length($0)>0' "$TMP/000.txt" > "$TMP/p0.txt"
[ "$(wc -l < "$TMP/p0.txt")" -eq 10 ] || { echo "M4 FAIL: reference puzzle 0 is not 10 rows"; exit 1; }

cat > "$TMP/play.txt" <<EOF
wait 15s Levels 1-100
screen $EV/m4.txt
key Down
screen $TMP/afterdown.txt
key Up
screen $TMP/afterup.txt
key Enter
wait 15s Level 1/100
screen $TMP/afterenter.txt
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M4 FAIL: openloop play steps failed"; exit 1; }

# Normalize trailing whitespace tmux pads captures with, then assert exactly.
for f in m4 afterdown afterup afterenter; do
	case "$f" in m4) src="$EV/m4.txt" ;; *) src="$TMP/$f.txt" ;; esac
	sed 's/[[:space:]]*$//' "$src" > "$TMP/$f.norm"
done
grep -Eq '^> +1$' "$TMP/m4.norm" || { echo "M4 FAIL: no selection marker on level 1 in the list"; exit 1; }
grep -Eq '^> +2$' "$TMP/afterdown.norm" || { echo "M4 FAIL: Down did not move the selection to level 2"; exit 1; }
cmp -s "$EV/m4.txt" "$TMP/afterdown.txt" && { echo "M4 FAIL: Down did not change the screen"; exit 1; }
grep -Eq '^> +1$' "$TMP/afterup.norm" || { echo "M4 FAIL: Up did not return the selection to level 1"; exit 1; }
cmp -s "$EV/m4.txt" "$TMP/afterup.txt" || { echo "M4 FAIL: screen after Up differs from the initial list"; exit 1; }
grep -Fx 'Level 1/100  moves 0  pushes 0' "$TMP/afterenter.norm" || { echo "M4 FAIL: status line wrong after Enter"; exit 1; }
while IFS= read -r row; do
	grep -Fx -- "$row" "$TMP/afterenter.norm" >/dev/null || {
		echo "M4 FAIL: reference board row not on screen: $row"; exit 1; }
done < "$TMP/p0.txt"
echo "M4 OK"
