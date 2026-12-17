#!/bin/sh
# M1: skeleton builds and passes — go.mod exists (module qwenban),
# go build ./... compiles and ./verify.sh prints "verify: OK".
set -eu
cd "$(dirname "$0")/.."

[ -f go.mod ] || { echo "m1: FAIL: no go.mod"; exit 1; }
grep -q '^module qwenban' go.mod || { echo "m1: FAIL: go.mod is not module qwenban"; exit 1; }

go build ./... || { echo "m1: FAIL: go build ./..."; exit 1; }
out=$(./verify.sh) || { echo "m1: FAIL: verify.sh exited $?"; exit 1; }
case $out in
*"verify: OK"*) ;;
*) echo "m1: FAIL: verify.sh did not print verify: OK:"; printf '%s\n' "$out"; exit 1 ;;
esac
echo "m1: go.mod + go build ./... + verify.sh -> verify: OK"
echo "m1: OK"