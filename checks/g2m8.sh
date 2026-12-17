#!/bin/sh
# g2m8 (M8): release 0.2.0 prepared — ./qwenban --version prints 0.2.0;
# CHANGELOG.md has a ## [0.2.0] section; ci.yml runs the solver outcome
# on puzzles of each Boxoban set on push and pull_request; release.yml
# builds the linux amd64 binary on v* tags with the CHANGELOG section as
# notes; README documents solve, hints, own level files and the progress
# path. All local greps; the tag itself is a person's.
set -eu
cd "$(dirname "$0")/.."

BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
out=$("$BIN" --version)
[ "$out" = "qwenban 0.2.0" ] || { echo "g2m8: FAIL: --version printed '$out', want 'qwenban 0.2.0'"; exit 1; }
echo "g2m8: --version -> $out"

grep -q '^## \[0.2.0\]' CHANGELOG.md || { echo "g2m8: FAIL: CHANGELOG.md lacks '## [0.2.0]'"; exit 1; }
echo "g2m8: CHANGELOG.md has a ## [0.2.0] section"

ci=.github/workflows/ci.yml
grep -q '^  push:' "$ci" && grep -q '^  pull_request:' "$ci" || { echo "g2m8: FAIL: ci.yml lacks push/pull_request triggers"; exit 1; }
grep -q 'testdata/unfiltered' "$ci" || { echo "g2m8: FAIL: ci.yml does not solve the unfiltered fixtures"; exit 1; }
grep -q 'testdata/hard' "$ci" || { echo "g2m8: FAIL: ci.yml does not solve the hard fixtures"; exit 1; }
grep -q 'solve' "$ci" || { echo "g2m8: FAIL: ci.yml lacks a solve step"; exit 1; }
echo "g2m8: ci.yml runs the solver outcome on puzzles of each set"

rel=.github/workflows/release.yml
grep -q "'v\*'" "$rel" || { echo "g2m8: FAIL: release.yml lacks v* tags"; exit 1; }
grep -q 'GOARCH: amd64' "$rel" || { echo "g2m8: FAIL: release.yml lacks the linux amd64 build"; exit 1; }
grep -q 'CHANGELOG.md' "$rel" || { echo "g2m8: FAIL: release.yml lacks the CHANGELOG notes"; exit 1; }
echo "g2m8: release.yml builds linux amd64 on v* with the CHANGELOG notes"

grep -q 'qwenban solve' README.md || { echo "g2m8: FAIL: README.md lacks 'qwenban solve'"; exit 1; }
grep -q 'qwenban play' README.md || { echo "g2m8: FAIL: README.md lacks 'qwenban play'"; exit 1; }
grep -q 'XDG_DATA_HOME' README.md || { echo "g2m8: FAIL: README.md lacks the progress path"; exit 1; }
grep -q 'hint' README.md || { echo "g2m8: FAIL: README.md lacks the hint key"; exit 1; }
echo "g2m8: README documents solve, play, hints and the progress path"

grep -q 'solve' TRY-IT.md || { echo "g2m8: FAIL: TRY-IT.md lacks a solve step"; exit 1; }
echo "g2m8: TRY-IT.md has the solver steps"

for i in 1 2 3 4 5 6 7 8; do
	grep -q "g2m$i" CHECKS.md || { echo "g2m8: FAIL: CHECKS.md lacks g2m$i"; exit 1; }
done
echo "g2m8: CHECKS.md lists g2m1-g2m8"
echo "g2m8: OK"