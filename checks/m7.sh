#!/bin/sh
# M7: CI, README and release plumbing — all judged locally, no push,
# tag or release needed. CI runs gofmt/vet/test/build and the headless
# outcome on push and PR; a v* tag workflow builds linux/amd64 and
# publishes the CHANGELOG section; README covers install, keys,
# headless, level source and licence; verify.sh passes; --version
# prints the goal's final version; no binaries are committed.
set -e
cd "$(dirname "$0")/.."

fail() { echo "m7: $1"; exit 1; }

ci=.github/workflows/ci.yml
rel=.github/workflows/release.yml
[ -f "$ci" ] || fail "missing $ci"
[ -f "$rel" ] || fail "missing $rel"

grep -qE '^[[:space:]]*push:' "$ci" || fail "ci does not run on push"
grep -q "pull_request" "$ci" || fail "ci does not run on pull_request"
grep -q "gofmt" "$ci" || fail "ci does not check gofmt"
grep -q "go vet" "$ci" || fail "ci does not run go vet"
grep -q "go test ./..." "$ci" || fail "ci does not run go test"
grep -q "go build" "$ci" || fail "ci does not build"
grep -qi "headless" "$ci" || fail "ci does not check the headless outcome"

grep -qF "v*" "$rel" || fail "release does not trigger on v* tags"
grep -qi "amd64" "$rel" || fail "release does not build linux amd64"
grep -qi "linux" "$rel" || fail "release does not build for linux"
grep -qi "CHANGELOG" "$rel" || fail "release does not use the CHANGELOG for notes"
grep -qi "gh release" "$rel" || fail "release does not publish a GitHub Release"

readme=README.md
[ -f "$readme" ] || fail "missing README.md"
grep -qi "go build" "$readme" || fail "README lacks install instructions"
grep -qi "headless" "$readme" || fail "README lacks headless mode"
grep -qi "undo" "$readme" || fail "README lacks the keys"
grep -qi "boxoban" "$readme" || fail "README lacks the level source"
grep -qi "apache" "$readme" || fail "README lacks the licence"

grep -q "0.1.0" CHANGELOG.md || fail "CHANGELOG lacks 0.1.0"

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
./verify.sh > "$tmp/verify.out" 2>&1 || { cat "$tmp/verify.out"; fail "verify.sh failed"; }
[ "$(tail -n 1 "$tmp/verify.out")" = "verify: ok" ] || fail "verify.sh does not end with 'verify: ok'"

go build -o qwenban .
[ "$(./qwenban --version)" = "0.2.0" ] || fail "--version does not print 0.2.0"

if git ls-files | grep -qE '^(qwenban|.*\.exe)$'; then
	fail "a binary is committed"
fi

echo "m7: ok"