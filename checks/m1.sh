#!/bin/sh
# M1 — the game still works (MVP): the repo gate ./verify.sh (empty gofmt -l,
# go vet, go build -o qwenban ., go test ./...) plus the five MVP checks of the
# previous goal (checks/legacy/m1..m5.sh: --version, one-line errors, the 100
# embedded levels vs the vendored Boxoban file, play/undo/restart via openloop
# play, headless solved/not solved, CI/release/README greps), each still OK.
set -e
cd "$(dirname "$0")/.."

fail() { echo "FAIL: $1"; exit 1; }

./verify.sh >/tmp/qwenban-m1-verify.out 2>&1 || { cat /tmp/qwenban-m1-verify.out; fail "verify.sh failed"; }
tail -1 /tmp/qwenban-m1-verify.out | grep -qx 'verify.sh: OK' || { cat /tmp/qwenban-m1-verify.out; fail "verify.sh did not print OK"; }
rm -f /tmp/qwenban-m1-verify.out

for m in 1 2 3 4 5; do
  out=$(sh checks/legacy/m$m.sh 2>&1) || { printf '%s\n' "$out"; fail "checks/legacy/m$m.sh failed"; }
  printf '%s\n' "$out" | tail -1 | grep -qx "m$m: OK" || { printf '%s\n' "$out"; fail "checks/legacy/m$m.sh did not print m$m: OK"; }
done

echo "m1: OK"