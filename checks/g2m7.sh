#!/bin/sh
# g2m7 (M7): bad files give clear errors — an empty file, a level not
# closed by walls and a level whose box and goal counts differ each
# give a one-line error naming the file and level, exit 1, no panic
# (no `panic:`/`goroutine`), from both `solve` and `play`.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
WORK=$(dirname "$BIN")

: > "$WORK/empty.xsb"
printf '#####\n#@$.#\n' > "$WORK/openclose.xsb"   # bottom wall missing
printf '########\n#@$ . .#\n#      #\n########\n' > "$WORK/counts.xsb" # 1 box, 2 goals

for spec in "empty:" "openclose:level 1" "counts:level 1"; do
	f=${spec%%:*}
	want=${spec#*:}
	for cmd in solve play; do
		rc=0
		out=$("$BIN" "$cmd" "$WORK/$f.xsb" 2>&1) || rc=$?
		[ "$rc" = 1 ] || { echo "g2m7: FAIL: $cmd $f.xsb exit $rc, want 1"; exit 1; }
		case $out in
		*panic:*goroutine*|*goroutine*) echo "g2m7: FAIL: $cmd $f.xsb panicked: $out"; exit 1 ;;
		esac
		case $out in
		*"$f.xsb"*) ;;
		*) echo "g2m7: FAIL: $cmd $f.xsb error does not name the file: $out"; exit 1 ;;
		esac
		if [ -n "$want" ]; then
			case $out in
			*"$want"*) ;;
			*) echo "g2m7: FAIL: $cmd $f.xsb error lacks '$want': $out"; exit 1 ;;
			esac
		fi
		lines=$(printf '%s\n' "$out" | wc -l)
		[ "$lines" = 1 ] || { echo "g2m7: FAIL: $cmd $f.xsb printed $lines lines: $out"; exit 1; }
		echo "g2m7: $cmd $f.xsb -> exit 1, one line: $out"
	done
done
echo "g2m7: OK"