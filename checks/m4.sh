#!/bin/sh
# M4: Level list on screen, driven like a person with openloop play: the
# list of 100 levels, arrows/WASD move the selection, Enter starts it,
# --level N starts that level directly; board chars, status line and hint
# line; a blocked move counts nothing.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH:/home/openloop/.local/bin"

go build -o qwenban .

openloop play --timeout 20s -- ./qwenban <<'EOF'
wait qwenban - Sokoban: levels 1-100
wait 100
key Down
key Enter
wait Level 11/100  moves 0  pushes 0
wait arrows/WASD move  u undo  r restart  Esc list  q quit
key Left
wait Level 11/100  moves 1  pushes 1
key Down
wait Level 11/100  moves 1  pushes 1
key Escape
wait qwenban - Sokoban: levels 1-100
key q
ended 0
EOF

# S moves the selection down a row on the list; Enter starts level 11.
openloop play --timeout 20s -- ./qwenban <<'EOF'
wait qwenban - Sokoban: levels 1-100
key s
key Enter
wait Level 11/100  moves 0  pushes 0
key w
wait Level 11/100  moves 1  pushes 1
key q
ended 0
EOF

# --level N starts that level directly.
openloop play --timeout 20s -- ./qwenban --level 5 <<'EOF'
wait Level 5/100  moves 0  pushes 0
wait ##########
key w
wait Level 5/100  moves 1  pushes 0
key q
ended 0
EOF

echo "m4: OK"
