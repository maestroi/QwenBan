#!/bin/sh
# M6: CI and release checks.
# A workflow runs on push and pull request doing go build, go vet,
# go test, empty gofmt -l and the headless outcome; a v* tag builds the
# linux amd64 binary and publishes a GitHub Release with the CHANGELOG
# section as notes; the goal ends at version 0.1.0; no build output or
# binary is ever committed. Checked without pushing anything.
set -eu
cd "$(dirname "$0")/.."

fail() { echo "m6: FAIL: $1"; exit 1; }

CI=.github/workflows/ci.yml
REL=.github/workflows/release.yml
[ -f "$CI" ] || fail "$CI missing"
[ -f "$REL" ] || fail "$REL missing"

grep -q '^on:' "$CI" || fail "ci.yml has no trigger"
grep -q 'push:' "$CI" || fail "ci.yml does not run on push"
grep -q 'pull_request:' "$CI" || fail "ci.yml does not run on pull request"
for step in 'go build' 'go vet' 'go test ./...' 'gofmt -l' '--headless'; do
	grep -q -- "$step" "$CI" || fail "ci.yml lacks: $step"
done
echo "m6: ci.yml runs go build, go vet, go test, gofmt -l and headless on push and pull_request"

grep -q "'v\*'" "$REL" || fail "release.yml does not trigger on v* tags"
grep -q 'go build' "$REL" || fail "release.yml does not build"
grep -q 'linux' "$REL" || fail "release.yml does not say linux"
grep -q 'gh release create' "$REL" || fail "release.yml does not publish a release"
grep -q 'CHANGELOG.md' "$REL" || fail "release.yml does not use the CHANGELOG as notes"
echo "m6: release.yml builds linux amd64 on v* tags and publishes with CHANGELOG notes"

# The goal ends at version 0.1.0: a local v0.1.0 tag builds a binary
# whose --version prints 0.1.0 (the release build overrides it from the
# tag; the tree carries 0.1.0).
git rev-parse v0.1.0 >/dev/null 2>&1 || git tag v0.1.0
go build -o qwenban .
out=$(./qwenban --version)
case $out in
*0.1.0*) ;;
*) fail "--version printed '$out', want 0.1.0" ;;
esac
echo "m6: git tag v0.1.0 + go build -> ./qwenban --version = $out"

# The built binary is ignored, not added; nothing binary is committed.
git check-ignore -q qwenban || fail "qwenban binary is not ignored"
if git status --porcelain | grep -q '^?? qwenban$'; then
	fail "qwenban binary shows up in git status"
fi
if git ls-files --cached | grep -qx qwenban; then
	fail "qwenban binary is committed"
fi
rm -f qwenban
echo "m6: after building, git ignores the binary and none is committed"
echo "m6: OK"