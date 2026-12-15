#!/bin/sh
# M1 — the v0.1.0 game runs on this branch, unchanged: go build works, verify.sh
# gates it (verify: OK), --version prints a qwenban <semver> line (0.1.0 when M1
# lands; the check stays version-agnostic because VERSION moves to 0.2.0 later),
# the committed root qwenban binary is untracked, and the TUI lists the numbered
# built-in levels and plays one (board of # walls, a move, undo, restart, quit).
# Fails until the milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M1 FAIL: go build"; exit 1; }

sh verify.sh 2>&1 | grep -q '^verify: OK$' || { echo "M1 FAIL: verify.sh did not print verify: OK"; exit 1; }

out="$("$TMP/qb" --version 2>&1)" && rc=0 || rc=$?
[ "$rc" -eq 0 ] || { echo "M1 FAIL: --version exit $rc, want 0"; exit 1; }
printf '%s\n' "$out" | grep -Eq '^qwenban [0-9]+\.[0-9]+\.[0-9]+' || { echo "M1 FAIL: --version line: $out"; exit 1; }

git ls-files --error-unmatch qwenban >/dev/null 2>&1 && { echo "M1 FAIL: root qwenban binary is still tracked"; exit 1; }

cat > "$TMP/play.txt" <<'EOF'
wait 15s Levels 1-100
key Enter
wait 15s Level 1/100  moves 0
expect ##########
key Up
expect moves 1
key u
expect moves 0
key r
expect moves 0
key q
ended 15s 0
EOF
/home/openloop/.local/bin/openloop play --size 100x40 -- "$TMP/qb" < "$TMP/play.txt" || {
	echo "M1 FAIL: TUI level list / play failed"; exit 1; }

echo "M1 OK"
