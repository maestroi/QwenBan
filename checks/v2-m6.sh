#!/bin/sh
# M6: solving a level in a custom file then quitting and
# relaunching shows the level marked with a check and
# "best N moves"; a file exists under $XDG_DATA_HOME/qwenban/;
# a different level file shows no marks; with XDG_DATA_HOME
# unset the default is ~/.local/share/qwenban/.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
PLAY=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
printf '%s\n' '#####' '#@$.#' '#####' > "$tmp/levels.xsb"
printf '%s\n' '#####' '#@$.#' '#####' > "$tmp/other.xsb"
# Solve level 1 (1 move), quit, then relaunch: the mark shows.
XDG_DATA_HOME="$tmp/xdg" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/levels.xsb" <<'SCRIPT' || { echo "v2-m6: first session failed"; exit 1; }
wait Select a level (1-1)
key Enter
wait Level 1/1  moves 0  pushes 0
key Right
wait Solved in 1 moves, 1 pushes. Enter: next level
key q
ended 0
SCRIPT
[ -n "$(ls -A "$tmp/xdg/qwenban" 2>/dev/null)" ] || { echo "v2-m6: no progress file under \$XDG_DATA_HOME/qwenban/"; exit 1; }
XDG_DATA_HOME="$tmp/xdg" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/levels.xsb" <<'SCRIPT' || { echo "v2-m6: relaunch did not show progress"; exit 1; }
wait Select a level (1-1)
expect > Level 1 ✓ best 1 moves
key q
ended 0
SCRIPT
# A different level file has no marks.
XDG_DATA_HOME="$tmp/xdg" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/other.xsb" <<'SCRIPT' || { echo "v2-m6: different-file session failed"; exit 1; }
wait Select a level (1-1)
screen /tmp/qwenban-v2-m6-other.txt
key q
ended 0
SCRIPT
if grep -q '✓\|best' /tmp/qwenban-v2-m6-other.txt; then
    echo "v2-m6: different file shows progress marks"; cat /tmp/qwenban-v2-m6-other.txt; exit 1
fi
rm -f /tmp/qwenban-v2-m6-other.txt
# Default location when XDG_DATA_HOME is unset.
env -u XDG_DATA_HOME HOME="$tmp/home" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/levels.xsb" <<'SCRIPT' || { echo "v2-m6: default-home session failed"; exit 1; }
wait Select a level (1-1)
key Enter
wait Level 1/1  moves 0  pushes 0
key Right
wait Solved in 1 moves, 1 pushes. Enter: next level
key q
ended 0
SCRIPT
[ -n "$(ls -A "$tmp/home/.local/share/qwenban" 2>/dev/null)" ] \
    || { echo "v2-m6: no progress file under ~/.local/share/qwenban/"; exit 1; }
env -u XDG_DATA_HOME HOME="$tmp/home" "$PLAY" play --size 80x24 -- "$tmp/qwenban" play "$tmp/levels.xsb" <<'SCRIPT' || { echo "v2-m6: default-home relaunch did not show progress"; exit 1; }
wait Select a level (1-1)
expect Level 1 ✓ best 1 moves
key q
ended 0
SCRIPT
echo "v2-m6: OK"
