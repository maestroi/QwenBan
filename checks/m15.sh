#!/bin/sh
# M8: docs, CI and release plumbing: --version prints 0.2.0; README
# documents solve, the hint key, playing own files and where progress
# is kept; CI on push/PR runs the solver outcome on puzzles of each
# set; a v*-tag workflow builds the linux/amd64 binary and publishes a
# GitHub Release with the CHANGELOG section as notes (judged from the
# files — nothing is pushed or published here).
set -e
cd "$(dirname "$0")/.."
go build -o qwenban .
[ "$(./qwenban --version)" = "0.2.0" ] || { echo "m15: --version does not print 0.2.0"; exit 1; }
grep -qi "solve" README.md || { echo "m15: README lacks solve"; exit 1; }
grep -qi "hint" README.md || { echo "m15: README lacks the hint key"; exit 1; }
grep -qi "progress" README.md || { echo "m15: README lacks progress"; exit 1; }
grep -qi "play" README.md || { echo "m15: README lacks play"; exit 1; }
grep -qi "level file" README.md || { echo "m15: README lacks playing own files"; exit 1; }
ci=.github/workflows/ci.yml
[ -f "$ci" ] || { echo "m15: missing $ci"; exit 1; }
grep -q "solve" "$ci" || { echo "m15: ci.yml lacks the solver outcome"; exit 1; }
grep -q "hard" "$ci" || { echo "m15: ci.yml lacks the hard set"; exit 1; }
rel=.github/workflows/release.yml
[ -f "$rel" ] || { echo "m15: missing $rel"; exit 1; }
grep -q "tags" "$rel" || { echo "m15: release.yml does not trigger on tags"; exit 1; }
grep -q "amd64" "$rel" || { echo "m15: release.yml does not build linux/amd64"; exit 1; }
grep -qi "gh release" "$rel" || { echo "m15: release.yml does not publish a GitHub Release"; exit 1; }
grep -q "## \[0.2.0\]" CHANGELOG.md || { echo "m15: CHANGELOG lacks a 0.2.0 section"; exit 1; }
echo "m15: ok"