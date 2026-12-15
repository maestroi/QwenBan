#!/bin/sh
# M8 — qwenban play FILE opens a level list titled by the file, numbered from 1,
# playable like the built-ins: the Wiki example (one push, solved), a made 20x10
# eight-box level (testdata/big8.xsb, written here and validated: 20 rows, 10
# cols, 8 boxes, 8 goals), and a Boxoban "; N" file (pinned unfiltered file
# fetched into testdata/ when missing). Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT
PLAY=/home/openloop/.local/bin/openloop
BASE="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409"

go build -o "$TMP/qb" . || { echo "M8 FAIL: go build"; exit 1; }

printf '#####\n#@$.# \n#####\n' > "$TMP/wiki.xsb"

mkdir -p testdata
cat > testdata/big8.xsb <<'EOF'
##########
#        #
#        #
#        #
#        #
#        #
#        #
#        #
#  ....  #
#  $$$$  #
#  @     #
#        #
#        #
#  ....  #
#  $$$$  #
#        #
#        #
#        #
#        #
##########
EOF
awk '
	NF { n++; if (length($0) != 10) bad = 1 }
	{ for (i = 1; i <= length($0); i++) { c = substr($0, i, 1); if (c == "$") b++; if (c == ".") g++ } }
	END { exit (n == 20 && !bad && b == 8 && g == 8) ? 0 : 1 }
' testdata/big8.xsb || { echo "M8 FAIL: big8.xsb is not 20x10 with 8 boxes and 8 goals"; exit 1; }

SRC="testdata/boxoban-unfiltered-000.txt"
[ -f "$SRC" ] || curl -fsS "$BASE/unfiltered/test/000.txt" -o "$SRC" || { echo "M8 FAIL: fetch $SRC"; exit 1; }

# Wiki example: titled list, one level, the single push solves it.
{
	echo "wait 15s wiki.xsb"
	echo "key Enter"
	echo "wait 15s #@\$."
	echo "key Right"
	echo "expect Solved in 1 moves"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play1.txt"
$PLAY --size 100x40 -- "$TMP/qb" play "$TMP/wiki.xsb" < "$TMP/play1.txt" || { echo "M8 FAIL: play wiki.xsb"; exit 1; }

# 20x10 eight-box level: list titled by the file, board plays (Up pushes).
{
	echo "wait 15s big8.xsb"
	echo "key Enter"
	echo "wait 15s $$$$"
	echo "key Up"
	echo "expect moves 1"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play2.txt"
$PLAY --size 100x40 -- "$TMP/qb" play testdata/big8.xsb < "$TMP/play2.txt" || { echo "M8 FAIL: play big8.xsb"; exit 1; }

# Boxoban "; N" file: titled list, levels playable.
{
	echo "wait 15s boxoban-unfiltered-000.txt"
	echo "key Enter"
	echo "wait 15s ##########"
	echo "key q"
	echo "ended 15s 0"
} > "$TMP/play3.txt"
$PLAY --size 100x40 -- "$TMP/qb" play "$SRC" < "$TMP/play3.txt" || { echo "M8 FAIL: play $SRC"; exit 1; }

echo "M8 OK"
