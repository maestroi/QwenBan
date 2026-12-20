#!/bin/sh
# g2-M3: bad and stuck give errors — an unsolvable level prints "no solution"
# exit 1; an empty file, a level not closed by walls, and unequal boxes and
# goals each give a one-line error naming file and level, exit 1, no panic.
cd "$(dirname "$0")/.." || exit 1
TMP=/tmp/opencode
mkdir -p "$TMP"

go build -o qwenban . || { echo "g2m3: build failed"; exit 1; }

# an unsolvable level: the only box sits in a corner off a goal
printf '#####\n#$  #\n#  @#\n#  .#\n#####\n' > "$TMP/g2m3dead.xsb"
out=$(./qwenban solve "$TMP/g2m3dead.xsb" 2>&1)
rc=$?
[ $rc -eq 1 ] || { echo "g2m3: dead level exit $rc, want 1"; exit 1; }
[ "$out" = "no solution" ] || { echo "g2m3: dead level output %q, want 'no solution': $out"; exit 1; }

# empty file
: > "$TMP/g2m3empty.xsb"
# level not closed by walls
printf '#####\n#@$.  #\n#####\n' > "$TMP/g2m3open.xsb"
# boxes != goals
printf '#####\n#@$.#\n#####\n\n#####\n#@$$.#\n#####\n' > "$TMP/g2m3count.xsb"

for f in g2m3empty g2m3open g2m3count; do
	err=$(./qwenban solve "$TMP/$f.xsb" 2>&1)
	rc=$?
	if [ $rc -ne 1 ]; then
		echo "g2m3: $f exit $rc, want 1"
		exit 1
	fi
	case $err in
	*panic*)
		echo "g2m3: $f panicked"
		exit 1
		;;
	esac
	lines=$(printf '%s\n' "$err" | wc -l)
	[ "$lines" -le 1 ] || { echo "g2m3: $f printed $lines lines, want 1"; exit 1; }
	[ -n "$err" ] || { echo "g2m3: $f printed nothing"; exit 1; }
	printf '%s' "$err" | grep -q "$f.xsb" || { echo "g2m3: $f error does not name the file: $err"; exit 1; }
	printf '%s' "$err" | grep -q "level" || { echo "g2m3: $f error does not name a level: $err"; exit 1; }
done

echo "g2m3: OK"