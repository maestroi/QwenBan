#!/bin/sh
# M3 — bad level files never panic: an empty file, a level not closed by walls,
# and box count != goal count each give a one-line error naming the file and the
# level, exit 1 — via solve and via play. Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M3 FAIL: go build"; exit 1; }

: > "$TMP/empty.xsb"
printf '#####\n#@$.#\n' > "$TMP/openclose.xsb"      # no bottom wall: player reaches the border
printf '#####\n#@$..# \n#####\n' > "$TMP/mismatch.xsb" # 1 box, 2 goals

for f in empty openclose mismatch; do
	for mode in solve play; do
		out="$("$TMP/qb" "$mode" "$TMP/$f.xsb" 2>&1)" && rc=0 || rc=$?
		[ "$rc" -eq 1 ] || { echo "M3 FAIL: $mode $f.xsb exit $rc, want 1: $out"; exit 1; }
		lines=$(printf '%s\n' "$out" | grep -c '[^ ]' || true)
		[ "$lines" -eq 1 ] || { echo "M3 FAIL: $mode $f.xsb printed $lines lines, want 1: $out"; exit 1; }
		case "$out" in *panic*|*goroutine*) echo "M3 FAIL: $mode $f.xsb panicked: $out"; exit 1 ;; esac
		printf '%s\n' "$out" | grep -q "$f.xsb" || { echo "M3 FAIL: $mode $f.xsb error does not name the file: $out"; exit 1; }
		printf '%s\n' "$out" | grep -Eq '(^|[^0-9])1([^0-9]|$)' || { echo "M3 FAIL: $mode $f.xsb error does not name the level: $out"; exit 1; }
	done
done

echo "M3 OK"
