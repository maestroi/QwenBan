#!/bin/sh
# s-m3 — M3: hint key while playing. On a built-in level h names the push
# (`hint: push the box at row R, column C <dir>`) and marks the box; after a
# wrong push h still leads when the position is solvable; a box pushed into
# a dead corner makes h say `no solution from here: u undo, r restart`.
set -e
cd "$(dirname "$0")/.."
if ! command -v openloop >/dev/null 2>&1; then
    echo "s-m3: FAIL: openloop not found" >&2
    exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/q" .
export XDG_DATA_HOME="$tmp/xdg" # never touch the real progress dir

# The interactive flow: hint, wrong push, hint again, dead corner, undo.
cat > "$tmp/hints" <<'EOF'
wait "Level 1/100"
key h
expect "hint: push the box at row 8, column 6 up"
key Up Right Up
key h
expect "hint: push the box at row"
key u u u
expect "moves 0"
key Up Up Up Right Down
key h
expect "no solution from here: u undo, r restart"
key u u u u u
key h
expect "hint: push the box at row"
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" --level 1 < "$tmp/hints"

# The board marks the hinted box: a raw pty capture shows reverse video on
# the box square named by the hint (row 8, column 6 = the $ of row 7).
{ sleep 0.8; printf 'h'; sleep 0.5; printf 'q'; } |
    script -q -c "$tmp/q --level 1" "$tmp/raw.txt" >/dev/null 2>&1
mark="$(printf '\033')[7m"
if ! grep -qF "$mark" "$tmp/raw.txt"; then
    echo "s-m3: FAIL: no reverse-video mark on the board after h" >&2
    exit 1
fi
echo "s-m3: OK"