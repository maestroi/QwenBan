#!/bin/sh
# M5: `qwenban play <file>` opens a level list titled by the file
# name, numbered from 1, for .xsb/.sok/.txt files separated by
# blank lines, ';' headers or titles, ragged rows allowed; Enter
# plays each level with the usual keys/status. A 20x10 level with
# eight boxes shows a 20-wide, 10-high board at moves 0.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
printf '%s\n' '; 0' '#####' '#@$.#' '#####' '' 'A second level' '######' '#@.$#' '######' > "$tmp/levels.xsb"
XDG_DATA_HOME="$tmp/xdg" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/levels.xsb" <<'SCRIPT' || { echo "v2-m5: .xsb play failed"; exit 1; }
wait Select a level (1-2)
expect levels.xsb
expect > Level 1
key Enter
wait Level 1/2  moves 0  pushes 0
key Right
wait Solved in 1 moves, 1 pushes. Enter: next level
key Enter
wait Level 2/2  moves 0  pushes 0
key Escape
wait Select a level (1-2)
expect > Level 2
key q
ended 0
SCRIPT
# Same content as a .txt file with '; N' headers.
printf '%s\n' '; 0' '#####' '#@$.#' '#####' '; 1' '######' '#@.$#' '######' > "$tmp/levels.txt"
XDG_DATA_HOME="$tmp/xdg" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/levels.txt" <<'SCRIPT' || { echo "v2-m5: .txt play failed"; exit 1; }
wait Select a level (1-2)
expect levels.txt
key Enter
wait Level 1/2  moves 0  pushes 0
key q
ended 0
SCRIPT
# 20x10 level with eight boxes and eight goals (.sok).
python3 - "$tmp/big.sok" <<'PY'
import sys
w, h = 20, 10
grid = [[' '] * w for _ in range(h)]
for x in range(w):
    grid[0][x] = '#'; grid[h-1][x] = '#'
for y in range(h):
    grid[y][0] = '#'; grid[y][w-1] = '#'
grid[1][1] = '@'
for x, y in [(3, 2), (6, 2), (9, 2), (12, 2), (15, 2), (4, 6), (9, 6), (14, 6)]:
    grid[y][x] = '$'
for x, y in [(17, 2), (3, 4), (8, 4), (13, 4), (18, 4), (5, 8), (10, 8), (16, 8)]:
    grid[y][x] = '.'
open(sys.argv[1], 'w').write('\n'.join(''.join(r) for r in grid) + '\n')
PY
XDG_DATA_HOME="$tmp/xdg" "$PLAY" play --size 100x40 -- "$tmp/qwenban" play "$tmp/big.sok" <<'SCRIPT' || { echo "v2-m5: 20x10 play failed"; exit 1; }
wait Select a level (1-1)
key Enter
wait Level 1/1  moves 0  pushes 0
screen /tmp/qwenban-v2-m5-big.txt
key q
ended 0
SCRIPT
python3 - <<'PY' || { echo "v2-m5: 20x10 board wrong"; cat /tmp/qwenban-v2-m5-big.txt; exit 1; }
lines = open('/tmp/qwenban-v2-m5-big.txt').read().splitlines()
board = lines[:10]
assert len(board) == 10 and all(len(r) == 20 for r in board), board
assert sum(r.count('$') for r in board) == 8, board
assert sum(r.count('.') for r in board) == 8, board
print('20x10 board with eight boxes and eight goals OK')
PY
rm -f /tmp/qwenban-v2-m5-big.txt
echo "v2-m5: OK"
