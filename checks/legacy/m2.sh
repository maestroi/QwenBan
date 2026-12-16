#!/bin/sh
# M2 — embedded levels 1–100 equal puzzles "; 0"–"; 99" of the pinned Boxoban
# file row for row (fidelity test vs the vendored copy, offline); LICENSE ships
# beside the level data.
set -e
cd "$(dirname "$0")/../.."

[ -f internal/levels/LICENSE ] || { echo "FAIL: internal/levels/LICENSE missing"; exit 1; }
grep -qi "apache license" internal/levels/LICENSE || { echo "FAIL: LICENSE is not Apache-2.0"; exit 1; }
[ -f internal/levels/testdata/000.txt ] || { echo "FAIL: vendored pinned file missing"; exit 1; }
n=$(grep -c '^; ' internal/levels/levels.txt)
[ "$n" -eq 100 ] || { echo "FAIL: levels.txt has $n puzzles, want 100"; exit 1; }
w=$(awk '/^; /{p=1} p && length($0)>10 {print; exit}' internal/levels/levels.txt || true)
[ -z "$w" ] || { echo "FAIL: level row wider than 10: $w"; exit 1; }

# Fidelity of all 100 levels vs the pinned file, offline (GOPROXY=off uses the
# vendored copy and the module cache only).
out=$(GOPROXY=off go test ./internal/levels/ -v 2>&1) || { printf '%s\n' "$out"; echo "FAIL: levels tests failed"; exit 1; }
printf '%s\n' "$out" | grep -q -- '--- PASS: TestAllMatchPinnedBoxobanFile' || { printf '%s\n' "$out"; echo "FAIL: fidelity test did not pass"; exit 1; }
printf '%s\n' "$out" | grep -q -- '--- PASS: TestLevelShape' || { printf '%s\n' "$out"; echo "FAIL: shape test did not pass"; exit 1; }

GOPROXY=off go test ./... >/dev/null || { echo "FAIL: go test ./... failed"; exit 1; }

echo "m2: OK"