#!/bin/sh
# M6: bad files give clear errors: a file with no level, a level not
# closed by walls, and a level whose boxes and goals differ each give
# one error line naming file and level, exit 1, never a panic — for
# solve and for play.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
printf '' > "$tmp/e1.xsb"
printf '#####\n#@$.#\n' > "$tmp/e2.xsb"
printf '#######\n#@$$.#\n#######\n' > "$tmp/e3.xsb"
for f in e1 e2 e3; do
	for cmd in solve play; do
		if out=$(./qwenban $cmd "$tmp/$f.xsb" 2>&1); then rc=0; else rc=$?; fi
		[ "$rc" -eq 1 ] || { echo "m13: $cmd $f exit $rc, want 1"; exit 1; }
		[ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] || { echo "m13: $cmd $f not one line: $out"; exit 1; }
		case "$out" in
		*panic*) echo "m13: $cmd $f panicked"; exit 1 ;;
		esac
		case "$out" in
		*"$f.xsb"*) ;;
		*) echo "m13: $cmd $f does not name the file: $out"; exit 1 ;;
		esac
		case "$out" in
		*"level 1"*) ;;
		*) echo "m13: $cmd $f does not name the level: $out"; exit 1 ;;
		esac
	done
done
echo "m13: ok"