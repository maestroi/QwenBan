#!/bin/sh
# s-m2 — M2: solve Boxoban puzzles. The first ten of unfiltered/test/000.txt
# and of hard/000.txt (pinned URLs, REFERENCES.md), each written to its own
# .xsb, each solved in seconds (timeout 60), every solution replayed to
# "solved": built-ins through --headless --level N, hard ones through
# --headless --file on the level.
set -e
cd "$(dirname "$0")/.."
if ! command -v openloop >/dev/null 2>&1; then
    echo "s-m2: FAIL: openloop not found" >&2
    exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/q" .
base="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409"
curl -fsS "$base/unfiltered/test/000.txt" -o "$tmp/unfiltered.txt"
curl -fsS "$base/hard/000.txt" -o "$tmp/hard.txt"

# Extract the first ten puzzles of each set, each in its own .xsb file.
python3 - "$tmp" <<'EOF'
import sys, os
tmp = sys.argv[1]
def extract(src, prefix):
    rows, n = [], -1
    for ln in open(src):
        ln = ln.rstrip("\n")
        if ln.startswith(";"):
            n = int(ln.split()[1]); rows = []
            if n >= 10: break
            continue
        if not ln.strip(): continue
        rows.append(ln)
        if len(rows) == 10:
            open(f"{tmp}/{prefix}{n:02d}.xsb", "w").write("\n".join(rows) + "\n")
            rows = []
extract(f"{tmp}/unfiltered.txt", "u")
extract(f"{tmp}/hard.txt", "h")
EOF

# Solve each and replay: built-ins on their level, hard ones on the file.
for i in 0 1 2 3 4 5 6 7 8 9; do
    start=$(date +%s)
    if ! sol="$(timeout 60 "$tmp/q" solve "$tmp/u$(printf '%02d' "$i").xsb")"; then
        echo "s-m2: FAIL: unfiltered $i: solve exited $?" >&2
        exit 1
    fi
    el=$(( $(date +%s) - start ))
    out="$("$tmp/q" --headless --level $((i + 1)) --moves "$sol" | tail -1)"
    echo "unfiltered $i: ${el}s, $out"
    if [ "$out" != "solved" ]; then
        echo "s-m2: FAIL: unfiltered $i solution does not end solved" >&2
        exit 1
    fi
done
for i in 0 1 2 3 4 5 6 7 8 9; do
    start=$(date +%s)
    if ! sol="$(timeout 60 "$tmp/q" solve "$tmp/h$(printf '%02d' "$i").xsb")"; then
        echo "s-m2: FAIL: hard $i: solve exited $?" >&2
        exit 1
    fi
    el=$(( $(date +%s) - start ))
    out="$("$tmp/q" --headless --file "$tmp/h$(printf '%02d' "$i").xsb" --level 1 --moves "$sol" | tail -1)"
    echo "hard $i: ${el}s, $out"
    if [ "$out" != "solved" ]; then
        echo "s-m2: FAIL: hard $i solution does not end solved" >&2
        exit 1
    fi
done
echo "s-m2: OK"