#!/bin/sh
# M3: the first ten puzzles of unfiltered/test/000.txt and of
# hard/000.txt at the pinned commit, each in its own .xsb file,
# are solved by `qwenban solve` within seconds, exit 0, one line
# of lurd/LURD only. Unfiltered solutions replay with
# --headless --level N (and lower-cased) to "solved"; hard
# solutions are replayed by an independent Python Sokoban
# simulation of the .xsb file.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
base=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409
curl -fsSL -o "$tmp/unfiltered.txt" "$base/unfiltered/test/000.txt" \
    || { echo "v2-m3: cannot download unfiltered file"; exit 1; }
curl -fsSL -o "$tmp/hard.txt" "$base/hard/000.txt" \
    || { echo "v2-m3: cannot download hard file"; exit 1; }
QB="$tmp/qwenban" TMP="$tmp" python3 - <<'PY' || { echo "v2-m3: solver/replay failed"; exit 1; }
import os, re, subprocess, sys, time

QB, TMP = os.environ["QB"], os.environ["TMP"]
D = {"u": (0, -1), "d": (0, 1), "l": (-1, 0), "r": (1, 0)}

def puzzles(path):
    sections = re.split(r'^; (\d+)\s*$', open(path).read(), flags=re.M)
    out = []
    for n in range(10):
        rows = [l for l in sections[2 + 2*n].strip("\n").splitlines() if l]
        assert len(rows) == 10 and all(len(r) == 10 for r in rows), (path, n)
        out.append(rows)
    return out

def replay(rows, sol):
    w, h = len(rows[0]), len(rows)
    walls, goals, boxes, player = set(), set(), set(), None
    for y, r in enumerate(rows):
        for x, ch in enumerate(r):
            if ch == '#': walls.add((x, y))
            elif ch == '.': goals.add((x, y))
            elif ch == '$': boxes.add((x, y))
            elif ch == '*': boxes.add((x, y)); goals.add((x, y))
            elif ch == '@': player = (x, y)
            elif ch == '+': player = (x, y); goals.add((x, y))
    for ch in sol.lower():
        dx, dy = D[ch]
        nxt = (player[0]+dx, player[1]+dy)
        if nxt in walls or not (0 <= nxt[0] < w and 0 <= nxt[1] < h):
            continue
        if nxt in boxes:
            beyond = (nxt[0]+dx, nxt[1]+dy)
            if beyond in walls or beyond in boxes or not (0 <= beyond[0] < w and 0 <= beyond[1] < h):
                continue
            boxes.discard(nxt); boxes.add(beyond)
        player = nxt
    return all(b in goals for b in boxes)

for label, path in [("unfiltered", f"{TMP}/unfiltered.txt"), ("hard", f"{TMP}/hard.txt")]:
    for n, rows in enumerate(puzzles(path)):
        f = f"{TMP}/{label}-{n}.xsb"
        open(f, "w").write("\n".join(rows) + "\n")
        start = time.time()
        r = subprocess.run([QB, "solve", f], capture_output=True, text=True, timeout=10)
        elapsed = time.time() - start
        if r.returncode != 0:
            sys.exit(f"{label} puzzle {n}: exit {r.returncode}, out={r.stdout!r} err={r.stderr!r}")
        lines = r.stdout.splitlines()
        if len(lines) != 1 or not re.fullmatch(r'[lurdLURD]+', lines[0]):
            sys.exit(f"{label} puzzle {n}: bad solution output {r.stdout!r}")
        sol = lines[0]
        if not replay(rows, sol):
            sys.exit(f"{label} puzzle {n}: solution does not replay to solved")
        if label == "unfiltered":
            for variant in (sol, sol.lower()):
                r = subprocess.run([QB, "--headless", "--level", str(n+1), "--moves", variant],
                                   capture_output=True, text=True)
                if r.returncode != 0 or r.stdout.splitlines()[-1] != "solved":
                    sys.exit(f"unfiltered puzzle {n}: headless replay of {variant!r} not solved")
        print(f"{label} puzzle {n}: solved in {elapsed:.2f}s ({len(sol)} moves)")
print("first ten of both sets solved and replayed")
PY
echo "v2-m3: OK"
