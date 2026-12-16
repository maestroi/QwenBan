#!/bin/sh
# M5: levels match Boxoban and headless play works. data/000.txt and
# its Apache-2.0 LICENSE are committed; the headless board of level N
# equals puzzle N-1's rows; a solution prints the board and "solved"
# (upper or lower case letters); a blocked move is a no-op; a letter
# that is no move gives one error line and exit 1.
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .

# The Boxoban file and its licence ship beside the levels.
[ -f levels/data/000.txt ] || { echo "m5: levels/data/000.txt missing"; exit 1; }
[ -f levels/data/LICENSE ] || { echo "m5: levels/data/LICENSE missing"; exit 1; }
grep -qi "apache license" levels/data/LICENSE || { echo "m5: LICENSE is not Apache-2.0"; exit 1; }

# puzzle N prints puzzle N's 10 rows from the committed file.
puzzle() {
	awk -v want="; $1" '$0 == want { f = 1; next } f && NF { print; c++; if (c == 10) exit }' levels/data/000.txt
}

# ll: both moves are blocked by walls, so the board is puzzle 0 as it
# stands, "not solved" last, exit 0.
if out=$(./qwenban --headless --level 1 --moves ll 2>&1); then rc=0; else rc=$?; fi
[ "$rc" -eq 0 ] || { echo "m5: headless ll exit $rc, want 0"; exit 1; }
[ "$(printf '%s\n' "$out" | wc -l)" -eq 11 ] || { echo "m5: headless ll printed $(printf '%s\n' "$out" | wc -l) lines, want 11"; exit 1; }
[ "$(printf '%s\n' "$out" | tail -n 1)" = "not solved" ] || { echo "m5: headless ll last line: $(printf '%s\n' "$out" | tail -n 1)"; exit 1; }
board=$(printf '%s\n' "$out" | head -n 10)
want=$(puzzle 0)
[ "$board" = "$want" ] || { echo "m5: level 1 board does not match puzzle 0"; printf '%s\n' "$board" "$want"; exit 1; }

# A blocked move is a no-op: the board after ll equals the untouched board.
[ "$board" = "$(./qwenban --headless --level 1 | head -n 10)" ] || { echo "m5: blocked moves changed the board"; exit 1; }

# The 42-move solution of level 1 solves it, upper and lower case.
sol="UUUUUUlurrlddddddrUUUrruullllrddrrUdlluurr"
[ "${#sol}" -eq 42 ] || { echo "m5: solution has ${#sol} moves, want 42"; exit 1; }
for s in "$sol" "$(printf '%s' "$sol" | tr 'A-Z' 'a-z')"; do
	if out=$(./qwenban --headless --level 1 --moves "$s" 2>&1); then rc=0; else rc=$?; fi
	[ "$rc" -eq 0 ] || { echo "m5: headless solution exit $rc"; exit 1; }
	[ "$(printf '%s\n' "$out" | tail -n 1)" = "solved" ] || { echo "m5: solution did not solve ($s)"; exit 1; }
done

# Levels match the file at two more places.
for n in 50 100; do
	b=$(./qwenban --headless --level "$n" | head -n 10)
	w=$(puzzle $((n - 1)))
	[ "$b" = "$w" ] || { echo "m5: level $n board does not match puzzle $((n - 1))"; exit 1; }
done

# A letter that is no move: one error line, exit 1, never a panic.
if out=$(./qwenban --headless --level 1 --moves X 2>&1); then rc=0; else rc=$?; fi
[ "$rc" -eq 1 ] || { echo "m5: bad move exit $rc, want 1"; exit 1; }
[ "$(printf '%s\n' "$out" | wc -l)" -eq 1 ] || { echo "m5: bad move not one line: $out"; exit 1; }
case "$out" in *panic*) echo "m5: bad move panicked"; exit 1 ;; esac

echo "m5: ok"