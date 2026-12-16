#!/bin/sh
# m3 — M3: headless play. Empty moves print the level's rows verbatim
# (ground truth: the pinned Boxoban file); a known solution ends on
# "solved"; a blocked move does nothing; a letter that is no move is a
# one-line error with exit 1.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
url="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"
curl -fsS "$url" -o "$tmp/000.txt"
python3 - "$tmp/000.txt" > "$tmp/puzzle0.txt" <<'EOF'
import sys
rows = []
for ln in open(sys.argv[1]):
    ln = ln.rstrip("\n")
    if ln.startswith(";"):
        if rows:
            break
        continue
    if not ln.strip():
        continue
    rows.append(ln)
    if len(rows) == 10:
        break
assert len(rows) == 10
print("\n".join(rows))
EOF

# Empty moves: the level's rows verbatim, then "not solved".
"$tmp/qwenban" --headless --level 1 --moves '' > "$tmp/out.txt"
head -10 "$tmp/out.txt" > "$tmp/got.txt"
if ! diff -u "$tmp/puzzle0.txt" "$tmp/got.txt" > "$tmp/diff.txt"; then
    echo "m3: FAIL: level 1 with no moves is not puzzle 0:" >&2
    cat "$tmp/diff.txt" >&2
    exit 1
fi
if [ "$(tail -1 "$tmp/out.txt")" != "not solved" ]; then
    echo "m3: FAIL: last line is not 'not solved'" >&2
    exit 1
fi

# A known solution (verified with an independent BFS solver and Python)
# prints the solved board and ends on "solved".
"$tmp/qwenban" --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR' > "$tmp/sol.txt"
if [ "$(tail -1 "$tmp/sol.txt")" != "solved" ]; then
    echo "m3: FAIL: known solution does not print 'solved'" >&2
    exit 1
fi
if head -10 "$tmp/sol.txt" | grep -q '[$.]'; then
    echo "m3: FAIL: solved board still has a loose box or bare goal" >&2
    exit 1
fi

# A blocked move does nothing, as in the game: level 1's player faces a
# wall to the left.
"$tmp/qwenban" --headless --level 1 --moves 'l' > "$tmp/blocked.txt"
head -10 "$tmp/blocked.txt" > "$tmp/got2.txt"
if ! diff -q "$tmp/puzzle0.txt" "$tmp/got2.txt" >/dev/null; then
    echo "m3: FAIL: blocked move changed the board" >&2
    exit 1
fi

# A letter that is no move: one-line error, exit 1, nothing on stdout.
set +e
"$tmp/qwenban" --headless --level 1 --moves 'x' > "$tmp/o.txt" 2> "$tmp/e.txt"
code=$?
set -e
if [ "$code" != 1 ]; then
    echo "m3: FAIL: bad move letter exited $code; want 1" >&2
    exit 1
fi
lines="$(wc -l < "$tmp/e.txt" | tr -d ' ')"
if [ "$lines" != "1" ] || [ -s "$tmp/o.txt" ]; then
    echo "m3: FAIL: bad move letter did not give one stderr line:" >&2
    cat "$tmp/e.txt" >&2
    exit 1
fi
echo "m3: OK"