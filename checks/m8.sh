#!/bin/sh
# M8: CI, release, README exist — a GitHub Actions workflow runs on
# push and pull_request doing go build, go vet, go test ./..., empty
# gofmt -l and the headless outcomes; a v*-tag workflow builds the
# linux amd64 binary and publishes a GitHub Release with the CHANGELOG
# section as notes; --version prints the tag's version (0.1.0); README
# covers install, keys, headless mode, level source and licence; the
# Apache-2.0 LICENSE ships next to the levels; no binary is committed.
# All local — nothing is pushed.
set -eu
cd "$(dirname "$0")/.."

fail() { echo "m8: FAIL: $1"; exit 1; }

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
echo "m8: ci.yml runs go build, go vet, go test, gofmt -l and headless on push and pull_request"

grep -q "'v\*'" "$REL" || fail "release.yml does not trigger on v* tags"
grep -q 'go build' "$REL" || fail "release.yml does not build"
grep -q 'linux' "$REL" || fail "release.yml does not say linux"
grep -q 'gh release create' "$REL" || fail "release.yml does not publish a release"
grep -q 'CHANGELOG.md' "$REL" || fail "release.yml does not use the CHANGELOG as notes"
echo "m8: release.yml builds linux amd64 on v* tags and publishes with CHANGELOG notes"

# The tree carries the current version (0.2.0 since goal 2; goal 1's
# 0.1.0 literal followed the tree at its release) and a build (the
# release build overrides it from the tag) prints it.
go build -o qwenban .
out=$(./qwenban --version)
case $out in
*0.2.0*) ;;
*) fail "--version printed '$out', want 0.2.0" ;;
esac
echo "m8: go build -o qwenban . -> ./qwenban --version = $out"

# README covers install, keys, headless mode, levels and licence.
for word in 'Install' 'go build -o qwenban' 'arrows' 'undo' 'restart' 'headless' 'Boxoban' 'LICENSE'; do
	grep -q -- "$word" README.md || fail "README lacks: $word"
done
echo "m8: README covers install, keys, headless, levels and licence"

[ -f levels/LICENSE ] || fail "levels/LICENSE missing"
grep -q 'Apache License' levels/LICENSE || fail "levels/LICENSE is not Apache-2.0"
echo "m8: levels/LICENSE (Apache-2.0) ships next to the levels"

# The built binary is ignored, not added; nothing binary is committed.
git check-ignore -q qwenban || fail "qwenban binary is not ignored"
if git status --porcelain | grep -q '^?? qwenban$'; then
	fail "qwenban binary shows up in git status"
fi
if git ls-files --cached | grep -qx qwenban; then
	fail "qwenban binary is committed"
fi
rm -f qwenban
echo "m8: after building, git ignores the binary and none is committed"
echo "m8: OK"