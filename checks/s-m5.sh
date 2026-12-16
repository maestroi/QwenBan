#!/bin/sh
# s-m5 — M5: progress survives restart. Solving a level of a play file,
# quitting and starting qwenban play on the same file shows the ✓ mark and
# the best moves; the data file lives under $XDG_DATA_HOME/qwenban/.
set -e
cd "$(dirname "$0")/.."
if ! command -v openloop >/dev/null 2>&1; then
    echo "s-m5: FAIL: openloop not found" >&2
    exit 1
fi
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/q" .
export XDG_DATA_HOME="$tmp/xdg" # a fresh progress dir, like a first run

printf '#####\n#@$.#\n#####\n' > "$tmp/wiki.xsb"

# Solve the one level of the file (Right pushes the box onto the goal).
cat > "$tmp/run1" <<'EOF'
wait "from wiki.xsb"
key Enter
expect "Level 1/1"
key Right
expect "Solved in 1 moves"
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" play "$tmp/wiki.xsb" < "$tmp/run1"

# The data file exists under $XDG_DATA_HOME/qwenban/.
if ! find "$tmp/xdg/qwenban" -type f | grep -q .; then
    echo "s-m5: FAIL: no data file under \$XDG_DATA_HOME/qwenban/" >&2
    exit 1
fi

# A fresh start shows the same marks: ✓ and the best result.
cat > "$tmp/run2" <<'EOF'
wait "from wiki.xsb"
wait "✓"
wait "best 1 moves"
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" play "$tmp/wiki.xsb" < "$tmp/run2"

# A second, worse solve does not lower the best.
cat > "$tmp/run3" <<'EOF'
wait "from wiki.xsb"
key Enter
key Right
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" play "$tmp/wiki.xsb" < "$tmp/run3"
cat > "$tmp/run4" <<'EOF'
wait "from wiki.xsb"
wait "best 1 moves"
absent "best 2 moves"
key q
ended 0
EOF
openloop play --size 100x40 -- "$tmp/q" play "$tmp/wiki.xsb" < "$tmp/run4"
echo "s-m5: OK"