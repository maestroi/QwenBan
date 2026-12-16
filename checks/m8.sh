#!/bin/sh
# M1: the old game is unchanged: every old check (m1-m7) passes with
# no FAIL, and the headless oracle still prints the board and
# solved/not solved for level 1. The loop covers m1-m7; m8 itself and
# the new checks are run by openloop gate alongside it.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fails=0
for f in checks/m1.sh checks/m2.sh checks/m3.sh checks/m4.sh checks/m5.sh checks/m6.sh checks/m7.sh; do
	if ! sh "$f" > "$tmp/$(basename "$f").out" 2>&1; then
		echo "FAIL $f"
		fails=$((fails + 1))
	fi
done
if out=$(./qwenban --headless --level 1 --moves rr 2>&1); then rc=0; else rc=$?; fi
[ "$rc" -eq 0 ] || { echo "m8: headless rr exit $rc"; exit 1; }
[ "$(printf '%s\n' "$out" | wc -l)" -eq 11 ] || { echo "m8: headless rr printed $(printf '%s\n' "$out" | wc -l) lines, want 11"; exit 1; }
last=$(printf '%s\n' "$out" | tail -n 1)
case "$last" in
solved | "not solved") ;;
*) echo "m8: headless rr last line: $last"; exit 1 ;;
esac
[ "$fails" -eq 0 ] || { echo "m8: $fails old checks failed"; exit 1; }
echo "m8: ok"