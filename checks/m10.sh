#!/bin/sh
# M10 — done means: README documents the solver, hints, own level files and
# progress; CI runs the solver on puzzles of each set; VERSION and CHANGELOG
# say 0.2.0 and the built binary agrees; a v0.2.0 GitHub Release exists with
# the CHANGELOG notes (the tag is pushed by a person). Fails until the
# milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M10 FAIL: go build"; exit 1; }
sh verify.sh 2>&1 | grep -q '^verify: OK$' || { echo "M10 FAIL: verify.sh did not print verify: OK"; exit 1; }

for word in solve hint progress; do
	grep -Eiq "$word" README.md || { echo "M10 FAIL: README does not document $word"; exit 1; }
done
grep -Eiq 'play|level file' README.md || { echo "M10 FAIL: README does not document playing own level files"; exit 1; }

test -f .github/workflows/ci.yml || { echo "M10 FAIL: no CI workflow"; exit 1; }
grep -q 'solve' .github/workflows/ci.yml || { echo "M10 FAIL: CI does not run the solver"; exit 1; }
grep -Eq 'unfiltered' .github/workflows/ci.yml || { echo "M10 FAIL: CI does not run the solver on the unfiltered set"; exit 1; }
grep -Eq 'hard' .github/workflows/ci.yml || { echo "M10 FAIL: CI does not run the solver on the hard set"; exit 1; }

V="$(tr -d '[:space:]' < VERSION)"
[ "$V" = "0.2.0" ] || { echo "M10 FAIL: VERSION is $V, want 0.2.0"; exit 1; }
grep -q "^## $V" CHANGELOG.md || { echo "M10 FAIL: CHANGELOG has no section for $V"; exit 1; }
out="$("$TMP/qb" --version 2>&1)"
[ "$out" = "qwenban $V" ] || { echo "M10 FAIL: --version prints [$out], want [qwenban $V]"; exit 1; }

gh release view v0.2.0 >/dev/null 2>&1 || { echo "M10 FAIL: no v0.2.0 GitHub Release (a person pushes the tag)"; exit 1; }

echo "M10 OK"
