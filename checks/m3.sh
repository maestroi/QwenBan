#!/bin/sh
# M3: headless play — prints the level's rows with standard chars and a last
# line solved/not solved, exit 0; lower case = same move, upper case = push;
# a blocked move does nothing; a non-move letter gives a one-line error, exit 1.
cd "$(dirname "$0")/.." || exit 1
TMP=/tmp/opencode
mkdir -p "$TMP"

go build -o qwenban . || { echo "m3: build failed"; exit 1; }

# an untouched level 1 prints its rows and "not solved", exit 0
./qwenban --headless --level 1 --moves "" > "$TMP/m3a" 2>&1
[ $? -eq 0 ] || { echo "m3: empty moves exit != 0"; exit 1; }
tail -n1 "$TMP/m3a" | grep -qx "not solved" || { echo "m3: empty moves last line: $(tail -n1 "$TMP/m3a")"; exit 1; }

# the printed board equals the level's raw rows (standard chars, untouched)
awk 'NR>1 && NR<=11' levels/boxoban000.txt > "$TMP/m3rows"
head -10 "$TMP/m3a" | diff -q - "$TMP/m3rows" > /dev/null \
	|| { echo "m3: board != level 1 rows"; exit 1; }

# "ll" is blocked (walls left and right of the player): board unchanged
./qwenban --headless --level 1 --moves ll > "$TMP/m3b" 2>&1
[ $? -eq 0 ] || { echo "m3: ll exit != 0"; exit 1; }
diff -q "$TMP/m3a" "$TMP/m3b" > /dev/null || { echo "m3: blocked move changed the board"; exit 1; }

# the recorded solution solves level 1: last line "solved", exit 0
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR > "$TMP/m3c" 2>&1
[ $? -eq 0 ] || { echo "m3: solution exit != 0"; exit 1; }
tail -n1 "$TMP/m3c" | grep -qx solved || { echo "m3: solution last line: $(tail -n1 "$TMP/m3c")"; exit 1; }

# lower case plays the same game as upper case (pushes worked out by the game)
./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr > "$TMP/m3d" 2>&1
diff -q "$TMP/m3c" "$TMP/m3d" > /dev/null || { echo "m3: lower case differs from upper case"; exit 1; }

# a bad letter: one-line error, exit 1, never a panic
err=$(./qwenban --headless --level 1 --moves lu!x 2>&1)
rc=$?
[ $rc -eq 1 ] || { echo "m3: bad letter exit $rc, want 1"; exit 1; }
case $err in *panic*) echo "m3: bad letter panicked"; exit 1 ;; esac
[ "$(printf '%s\n' "$err" | wc -l)" -le 1 ] || { echo "m3: bad letter printed >1 line"; exit 1; }
[ -n "$err" ] || { echo "m3: bad letter printed nothing"; exit 1; }

echo "m3: OK"