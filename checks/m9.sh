#!/bin/sh
# M9 — Done means: CI green on this branch (gh run list); README covers install,
# keys, headless mode, level source and licence; the Apache-2.0 LICENSE ships beside
# levels/000.txt and is named in the README; CHANGELOG.md has a ## 0.1.0 section;
# --version prints 0.1.0. The v0.1.0 tag and release are a person's job, not checked.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M9 FAIL: go build"; exit 1; }
ver="$("$TMP/qb" --version 2>&1)" || { echo "M9 FAIL: --version failed"; exit 1; }
printf '%s\n' "$ver" | grep -q '0\.1\.0' || { echo "M9 FAIL: --version is '$ver', want 0.1.0"; exit 1; }

[ -f levels/000.txt ] || { echo "M9 FAIL: levels/000.txt missing"; exit 1; }
[ -f levels/LICENSE ] || { echo "M9 FAIL: levels/LICENSE missing (must ship beside the levels)"; exit 1; }
grep -qi 'apache license' levels/LICENSE || { echo "M9 FAIL: levels/LICENSE is not Apache-2.0"; exit 1; }

[ -f README.md ] || { echo "M9 FAIL: README.md missing"; exit 1; }
grep -qi 'install' README.md || { echo "M9 FAIL: README does not cover install"; exit 1; }
grep -qiE 'wasd|arrow' README.md || { echo "M9 FAIL: README does not cover the keys"; exit 1; }
grep -qi 'headless' README.md || { echo "M9 FAIL: README does not cover headless mode"; exit 1; }
grep -qi 'boxoban' README.md || { echo "M9 FAIL: README does not name the level source"; exit 1; }
grep -qi 'licen[sc]e' README.md || { echo "M9 FAIL: README does not name the licence"; exit 1; }

[ -f CHANGELOG.md ] || { echo "M9 FAIL: CHANGELOG.md missing"; exit 1; }
grep -q '^## 0\.1\.0' CHANGELOG.md || { echo "M9 FAIL: CHANGELOG.md has no ## 0.1.0 section"; exit 1; }

branch=$(git branch --show-current)
gh run list --branch "$branch" --limit 20 > "$TMP/runs" 2>&1 || { echo "M9 FAIL: gh run list: $(head -1 "$TMP/runs")"; exit 1; }
grep -q 'success' "$TMP/runs" || { echo "M9 FAIL: no successful CI run on branch $branch"; cat "$TMP/runs"; exit 1; }
echo "M9 OK"
