#!/bin/sh
# M9: every built-in level is puzzle N-1 of the pinned Boxoban file.
# Downloads unfiltered/test/000.txt at the pinned commit, splits it on
# "; N" headers, and diffs all 100 initial boards from the binary.
# Also checks each level is 10x10 with 4 boxes, 4 goals, 1 player, and
# that the Apache-2.0 LICENSE ships next to the levels.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
[ -f internal/levels/data/LICENSE ] || { echo "m9: LICENSE missing next to levels"; exit 1; }
grep -q 'Apache License' internal/levels/data/LICENSE || { echo "m9: LICENSE is not Apache"; exit 1; }
curl -fsSL -o "$tmp/000.txt" https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt \
    || { echo "m9: cannot download pinned Boxoban file"; exit 1; }
QB="$tmp/qwenban" EXPECTED="$tmp/000.txt" python3 - <<'PY' || { echo "m9: level mismatch"; exit 1; }
import os, re, subprocess, sys
sections = re.split(r'^; (\d+)\s*$', open(os.environ["EXPECTED"]).read(), flags=re.M)
if len(sections) < 201:
    sys.exit("fewer than 100 puzzles in downloaded file")
for n in range(100):
    if int(sections[1 + 2*n]) != n:
        sys.exit(f"header order wrong at puzzle {n}")
    want = [l for l in sections[2 + 2*n].strip("\n").splitlines() if l]
    out = subprocess.run([os.environ["QB"], "--headless", "--level", str(n+1), "--moves", ""],
                         capture_output=True, text=True)
    got = out.stdout.splitlines()
    if out.returncode != 0 or got[:10] != want or got[10:] != ["not solved"]:
        sys.exit(f"level {n+1} differs from puzzle {n}")
    joined = "".join(want)
    if len(want) != 10 or any(len(r) != 10 for r in want) \
       or joined.count("$") != 4 or joined.count(".") != 4 or joined.count("@") != 1:
        sys.exit(f"level {n+1} is not 10x10 with 4 boxes / 4 goals / 1 player")
print("all 100 levels match the pinned Boxoban file")
PY
echo "m9: OK"
