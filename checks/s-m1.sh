#!/bin/sh
# s-m1 — M1: solve one level. The Wiki example solves with one right push
# (R, exit 0, replay ends solved); the dead level prints "no solution",
# exit 1; solution letters are only l u r d in either case.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/q" .

# The Wiki example: ##### / #@$.# / ##### — one right push solves it.
printf '#####\n#@$.#\n#####\n' > "$tmp/t.xsb"
set +e
"$tmp/q" solve "$tmp/t.xsb" > "$tmp/sol.txt" 2> "$tmp/err.txt"
code=$?
set -e
if [ "$code" != 0 ]; then
    echo "s-m1: FAIL: solve exited $code; want 0" >&2
    cat "$tmp/err.txt" >&2
    exit 1
fi
sol="$(cat "$tmp/sol.txt")"
case "$sol" in
    R|r) ;;
    *) echo "s-m1: FAIL: solution is '$sol'; want R" >&2; exit 1 ;;
esac

# The solution replays to solved through the game's own rules.
out="$("$tmp/q" --headless --file "$tmp/t.xsb" --level 1 --moves "$sol")"
if [ "$(printf '%s\n' "$out" | tail -1)" != "solved" ]; then
    echo "s-m1: FAIL: solution does not end solved: $out" >&2
    exit 1
fi

# A dead level: the box cannot reach the goal. One line on stdout, exit 1.
printf '#####\n#$@.#\n#####\n' > "$tmp/dead.xsb"
set +e
"$tmp/q" solve "$tmp/dead.xsb" > "$tmp/o.txt" 2> "$tmp/e.txt"
code=$?
set -e
if [ "$code" != 1 ]; then
    echo "s-m1: FAIL: dead level exited $code; want 1" >&2
    exit 1
fi
if [ "$(cat "$tmp/o.txt")" != "no solution" ] || [ -s "$tmp/e.txt" ]; then
    echo "s-m1: FAIL: dead level gave stdout '$(cat "$tmp/o.txt")' stderr '$(cat "$tmp/e.txt")'" >&2
    exit 1
fi

# The Wiki solution uses only solution letters, upper case = push.
if ! printf '%s' "$sol" | grep -qE '^[lLRuUdDrR]+$'; then
    echo "s-m1: FAIL: solution '$sol' has non-letter characters" >&2
    exit 1
fi
echo "s-m1: OK"