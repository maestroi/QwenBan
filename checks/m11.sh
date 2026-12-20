#!/bin/sh
# M11 (locally provable part only): version is the current
# release (updated to 0.2.0 by the solver/hints goal), no binary is
# committed, the CI workflow covers build/vet/test/gofmt/headless on
# push and pull request, the release workflow builds linux/amd64 from
# a v* tag, and README/CHANGELOG carry the required sections.
# Pushing a tag / publishing a release / merging a PR is a human action
# and is never required here.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
[ "$("$tmp/qwenban" --version)" = "qwenban 0.2.0" ] || { echo "m11: --version is not qwenban 0.2.0"; exit 1; }
if git ls-files | grep -qx 'qwenban'; then echo "m11: binary committed"; exit 1; fi
for f in .github/workflows/ci.yml .github/workflows/release.yml README.md CHANGELOG.md; do
    [ -f "$f" ] || { echo "m11: missing $f"; exit 1; }
done
grep -q 'pull_request' .github/workflows/ci.yml || { echo "m11: CI not on pull_request"; exit 1; }
for needle in 'go build' 'go vet' 'go test ./...' 'gofmt -l' '--headless'; do
    grep -qF -- "$needle" .github/workflows/ci.yml || { echo "m11: CI missing $needle"; exit 1; }
done
grep -q '"v\*"' .github/workflows/release.yml || { echo "m11: release not on v* tags"; exit 1; }
grep -q 'GOARCH: amd64' .github/workflows/release.yml || { echo "m11: release not linux/amd64"; exit 1; }
grep -q '## \[0.2.0\]' CHANGELOG.md || { echo "m11: CHANGELOG has no 0.2.0 section"; exit 1; }
for needle in 'go build -o qwenban .' '--level' '--version' '--headless' 'WASD' 'Boxoban' 'Apache-2.0'; do
    grep -qF -- "$needle" README.md || { echo "m11: README missing $needle"; exit 1; }
done
echo "m11: OK"
