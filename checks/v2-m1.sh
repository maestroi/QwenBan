#!/bin/sh
# v2-M1: nothing breaks — the existing game behaves exactly as
# before. Delegates to the original acceptance checks m1-m5 and
# m8 (build/version, bad input, headless boards, case/blocked
# moves, interactive push/undo, and the level list), which must
# all keep passing unchanged.
set -u
cd "$(dirname "$0")/.."
for m in m1 m2 m3 m4 m5 m8; do
    echo "v2-m1: running checks/$m.sh"
    sh "checks/$m.sh" || { echo "v2-m1: checks/$m.sh failed"; exit 1; }
done
echo "v2-m1: OK"
