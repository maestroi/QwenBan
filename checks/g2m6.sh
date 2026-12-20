#!/bin/sh
# g2-M6: play external files — qwenban play FILE opens a list titled by the
# file name, numbered from 1, playable like the built-ins (arrows, push,
# undo, restart); classic and Boxoban '; N' files both work; the Wiki example
# solves (the box ends as '*') and a fetched file renders 10x10 boards.
cd "$(dirname "$0")/.." || exit 1

OL=$(command -v openloop || echo /home/openloop/.local/bin/openloop)
TMP=/tmp/opencode
mkdir -p "$TMP"

go build -o qwenban . || { echo "g2m6: build failed"; exit 1; }

# the Wiki example: list titled by the file name, Enter plays, the push
# solves it with the box ending as '*'
printf '#####\n#@$.#\n#####\n' > "$TMP/g2m6wiki.xsb"
printf '%s\n' \
	'wait qwenban' \
	'expect qwenban - g2m6wiki.xsb  levels 1-1' \
	'key Enter' \
	'wait Level 1/1  moves 0  pushes 0' \
	'key Right' \
	'expect Solved in 1 moves, 1 pushes' \
	'expect # @*#' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban play "$TMP/g2m6wiki.xsb" || { echo "g2m6: wiki file play failed"; exit 1; }

# a 20x10 level with eight boxes, made for the test
python3 - > "$TMP/g2m6big.xsb" <<'EOF'
rows = [
"##########",
"#@       #",
"#  $$$$  #",
"#        #",
"#   .... #",
"#        #",
"#  $$$$  #",
"#        #",
"#   .... #",
"#        #",
] + ["##########"] * 10
print("\n".join(rows))
EOF
printf '%s\n' \
	'wait qwenban' \
	'expect qwenban - g2m6big.xsb  levels 1-1' \
	'key Enter' \
	'wait Level 1/1  moves 0  pushes 0' \
	'expect #  $$$$  #' \
	'expect #   .... #' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban play "$TMP/g2m6big.xsb" || { echo "g2m6: 20x10 file play failed"; exit 1; }

# a Boxoban-style file ('; N' headers): the second of two 10x10 puzzles plays
curl -sfL -o "$TMP/g2m6box.txt" https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt \
	|| { echo "g2m6: cannot fetch Boxoban file"; exit 1; }
awk '/^; 0$/{f=1} /^; 2$/{f=0} f' "$TMP/g2m6box.txt" > "$TMP/g2m6box.xsb"
printf '%s\n' \
	'wait qwenban' \
	'expect qwenban - g2m6box.xsb  levels 1-2' \
	'key Down' \
	'key Enter' \
	'wait Level 2/2  moves 0  pushes 0' \
	'expect ##########' \
	'key q' \
	'ended 0' \
	| XDG_DATA_HOME="$TMP" "$OL" play -- ./qwenban play "$TMP/g2m6box.xsb" || { echo "g2m6: Boxoban file play failed"; exit 1; }

echo "g2m6: OK"