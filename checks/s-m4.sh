#!/bin/sh
# s-m4 — M4: play your own files. The Wiki example (1 level) and a 20x10
# level with eight boxes play from their file lists, titled by the file
# name; a Boxoban-style file works the same; a file with no level, one not
# closed by walls, one with differing box/goal counts: one-line error, exit
# 1, no panic.
set -e
cd "$(dirname "$0")/.."
if ! command -v openloop >/dev/null 2>&1; then
    echo "s-m4: FAIL: openloop not found" >&2
    exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/q" .
export XDG_DATA_HOME="$tmp/xdg"

printf '#####\n#@$.#\n#####\n' > "$tmp/wiki.xsb"
cat > "$tmp/big.xsb" <<'EOF'
####################
#........          #
#$$$$$$$$          #
#                  #
#                  #
#         @        #
#                  #
#                  #
#                  #
####################
EOF
# A Boxoban-style file: levels with "; N" headers and blank lines between.
printf '; 0\n#####\n#@$.#\n#####\n\n; 1\n#######\n#@ $ .#\n#######\n' > "$tmp/boxoban3.xsb"

# The Wiki example file: list titled by the file, Enter plays, solves.
cat > "$tmp/p1" <<'EOF'
wait "from wiki.xsb"
expect ">   1"
key Enter
expect "#@$.#"
expect "Level 1/1"
key Right
expect "Solved in 1 moves"
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" play "$tmp/wiki.xsb" < "$tmp/p1"

# The 20x10 eight-box file: the board is 20 wide, standard characters.
cat > "$tmp/p2" <<'EOF'
wait "from big.xsb"
key Enter
expect "Level 1/1"
screen TMP/big1.txt
key q
ended 0
EOF
sed "s|TMP|$tmp|" "$tmp/p2" > "$tmp/p2r"
openloop play --size 100x40 -- "$tmp/q" play "$tmp/big.xsb" < "$tmp/p2r"
awk 'NR==2 { if (length($0) != 20 || $0 !~ /^#\.{8}/) exit 1 }
     NR==3 { if (length($0) != 20 || $0 !~ /^#\${8}/) exit 1 }
     END { if (NR < 10) exit 1 }' "$tmp/big1.txt" || {
    echo "s-m4: FAIL: the 20x10 board is not on screen as standard characters" >&2
    exit 1
}

# A Boxoban-style file (headers + blank lines) plays the same way.
cat > "$tmp/p3" <<'EOF'
wait "from boxoban3.xsb"
expect "Levels 1–2 of 2"
key Down
expect ">   2"
key Enter
expect "Level 2/2"
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" play "$tmp/boxoban3.xsb" < "$tmp/p3"

# Bad files: one-line error naming file and level, exit 1, no panic.
fail1() { # fail1 DESC ARGS...
    desc="$1"; shift
    set +e
    "$tmp/q" "$@" > "$tmp/o.txt" 2> "$tmp/e.txt"
    code=$?
    set -e
    if [ "$code" != 1 ]; then
        echo "s-m4: FAIL: $desc exited $code; want 1" >&2
        exit 1
    fi
    lines="$(wc -l < "$tmp/e.txt" | tr -d ' ')"
    if [ "$lines" != "1" ] || grep -qi panic "$tmp/e.txt"; then
        echo "s-m4: FAIL: $desc did not give one stderr line: $(cat "$tmp/e.txt")" >&2
        exit 1
    fi
}
printf '; just a comment\n\n' > "$tmp/empty.xsb"
fail1 "no levels" play "$tmp/empty.xsb"
grep -q "empty.xsb" "$tmp/e.txt" || { echo "s-m4: FAIL: no-levels error does not name the file" >&2; exit 1; }
printf '#####\n#@$.#\n' > "$tmp/open.xsb"
fail1 "not closed" play "$tmp/open.xsb"
grep -q "open.xsb" "$tmp/e.txt" && grep -q "level 1" "$tmp/e.txt" || { echo "s-m4: FAIL: not-closed error does not name file and level" >&2; exit 1; }
printf '######\n#@$. .#\n######\n' > "$tmp/mismatch.xsb"
fail1 "counts differ" play "$tmp/mismatch.xsb"
grep -q "mismatch.xsb" "$tmp/e.txt" && grep -q "level 1" "$tmp/e.txt" || { echo "s-m4: FAIL: counts error does not name file and level" >&2; exit 1; }
fail1 "missing file" play "$tmp/nope.xsb"
echo "s-m4: OK"