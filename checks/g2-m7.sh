#!/bin/sh
# M7 (0.2.0): release-ready docs and CI — README documents the solver,
# hints, own level files and where progress is kept; CHANGELOG has a 0.2.0
# section; --version prints qwenban 0.2.0; the CI workflow (push and PR)
# gains the solver outcomes, and the v*-tag workflow (linux amd64 binary,
# GitHub Release with the CHANGELOG section) exists — proven by the file
# plus the version print, without pushing a tag.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go build -o qwenban .

# README: solver, hints, own files, progress location.
grep -q 'qwenban solve FILE' README.md || { echo "g2-m7: README lacks the solver"; exit 1; }
grep -q '## Hints' README.md || { echo "g2-m7: README lacks the hints"; exit 1; }
grep -q 'qwenban play FILE' README.md || { echo "g2-m7: README lacks playing own files"; exit 1; }
grep -q 'XDG_DATA_HOME/qwenban' README.md || { echo "g2-m7: README lacks the progress location"; exit 1; }

# CHANGELOG: a 0.2.0 section, above 0.1.0.
grep -q '^## 0.2.0' CHANGELOG.md || { echo "g2-m7: CHANGELOG lacks 0.2.0"; exit 1; }

# Version: the binary prints the manifest version.
out=$(./qwenban --version)
[ "$out" = "qwenban 0.2.0" ] || { echo "g2-m7: --version printed: $out"; exit 1; }

# CI: push and PR triggers, verify, solver outcomes, release job.
ci=.github/workflows/ci.yml
grep -q 'pull_request:' "$ci" || { echo "g2-m7: CI lacks the PR trigger"; exit 1; }
grep -q 'solver outcomes' "$ci" || { echo "g2-m7: CI lacks the solver outcomes"; exit 1; }
grep -q "refs/tags/v" "$ci" || { echo "g2-m7: CI lacks the tag trigger"; exit 1; }
grep -q 'GOOS=linux GOARCH=amd64' "$ci" || { echo "g2-m7: CI lacks the linux amd64 build"; exit 1; }
grep -q 'action-gh-release' "$ci" || { echo "g2-m7: CI lacks the GitHub Release step"; exit 1; }
grep -q 'CHANGELOG.md' "$ci" || { echo "g2-m7: CI lacks the CHANGELOG notes"; exit 1; }

# The release notes the workflow extracts really exist for 0.2.0.
notes=$(awk -v v="0.2.0" 'index($0, "## " v) == 1 {f = 1; next} /^## / {f = 0} f' CHANGELOG.md)
[ -n "$notes" ] || { echo "g2-m7: CHANGELOG 0.2.0 section is empty"; exit 1; }

echo "g2-m7: OK"