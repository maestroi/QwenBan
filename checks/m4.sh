#!/bin/sh
# m4 — M4: every built-in level is the Boxoban level it claims to be:
# level N is puzzle N-1 of the pinned unfiltered/test/000.txt, drawn row
# for row. Diffs all 100 levels against the file fetched from the pinned URL.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
url="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"
curl -fsS "$url" -o "$tmp/000.txt"
python3 - "$tmp/000.txt" "$tmp" <<'EOF'
import sys, os
rows, n = [], -1
for ln in open(sys.argv[1]):
    ln = ln.rstrip("\n")
    if ln.startswith(";"):
        n = int(ln.split()[1])
        rows = []
        if n >= 100:
            break
        continue
    if not ln.strip():
        continue
    rows.append(ln)
    if len(rows) == 10:
        with open(os.path.join(sys.argv[2], "p%02d.txt" % n), "w") as f:
            f.write("\n".join(rows) + "\n")
        rows = []
assert os.path.exists(os.path.join(sys.argv[2], "p99.txt")), "missing puzzle 99"
EOF
for n in $(seq 1 100); do
    p="$(printf '%02d' $((n - 1)))"
    "$tmp/qwenban" --headless --level "$n" --moves '' > "$tmp/out.txt"
    total="$(wc -l < "$tmp/out.txt" | tr -d ' ')"
    if [ "$total" != "11" ]; then
        echo "m4: FAIL: level $n printed $total lines; want 11" >&2
        exit 1
    fi
    head -10 "$tmp/out.txt" > "$tmp/got.txt"
    if ! diff -u "$tmp/p$p.txt" "$tmp/got.txt" > "$tmp/diff.txt"; then
        echo "m4: FAIL: level $n differs from puzzle $p:" >&2
        cat "$tmp/diff.txt" >&2
        exit 1
    fi
done
echo "m4: OK (100 levels match the pinned Boxoban file row for row)"