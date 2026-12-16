#!/bin/sh
# m2 — M2 (MVP): list and play a level, driven like a person with
# openloop play: selection moves, Enter starts, arrows push and count,
# u undoes, r restarts, solving shows the solved line, Enter goes to the
# next level, q quits and restores the terminal. Two identical runs end on
# identical screens, compared with openloop look (must agree 100%).
set -e
cd "$(dirname "$0")/.."
if ! command -v openloop >/dev/null 2>&1; then
    echo "m2: FAIL: openloop not found" >&2
    exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .

# The journey a person takes: list -> level 2 -> back -> level 1 ->
# push, undo, restart, the 23-arrow solution, undo after solving, push
# again, next level, quit. Every expect is a thing the person sees.
cat > "$tmp/journey" <<'SCRIPT'
wait qwenban
expect Boxoban levels
key Down
expect ">   2"
key Enter
expect "Level 2/100  moves 0  pushes 0"
key Escape
expect qwenban
key Up
expect ">   1"
key Enter
expect "Level 1/100  moves 0  pushes 0"
key Up
expect "moves 1  pushes 1"
key u
expect "moves 0  pushes 0"
key r
expect "Level 1/100  moves 0  pushes 0"
key Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right
expect "Solved in 23 moves, 15 pushes. Enter: next level"
key u
expect "Level 1/100  moves 22  pushes 14"
key Right
expect "Solved in 23 moves, 15 pushes."
key Enter
expect "Level 2/100  moves 0  pushes 0"
key q
ended 0
absent "Boxoban levels"
absent "moves"
SCRIPT
openloop play --size 100x40 -- "$tmp/qwenban" < "$tmp/journey"

# openloop look against a saved screen: the same short session run twice
# must end on identical screens.
cat > "$tmp/shot" <<SCRIPT
wait "Level 3/100  moves 0  pushes 0"
sleep 0.3
screen $tmp/screen-a.txt
key q
ended 0
SCRIPT
sed "s/screen-a/screen-b/" "$tmp/shot" > "$tmp/shot-b"
openloop play --size 100x40 -- "$tmp/qwenban" --level 3 < "$tmp/shot"
openloop play --size 100x40 -- "$tmp/qwenban" --level 3 < "$tmp/shot-b"
# Render each captured screen as a half-block capture (non-space = block)
# and let openloop look compare them.
sed 's/[^ ]/█/g' "$tmp/screen-a.txt" > "$tmp/a.hb"
sed 's/[^ ]/█/g' "$tmp/screen-b.txt" > "$tmp/b.hb"
look_out="$(openloop look "$tmp/b.hb" --ref "$tmp/a.hb" -o "$tmp/look.png")" || {
    echo "m2: FAIL: openloop look failed:" >&2
    echo "$look_out" >&2
    exit 1
}
echo "$look_out"
case "$look_out" in
*100.0%*) ;;
*)
    echo "m2: FAIL: screens differ between runs:" >&2
    exit 1
    ;;
esac
echo "m2: OK"