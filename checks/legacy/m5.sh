#!/bin/sh
# M5 (local, pre-merge) — CI workflow exists with the goal's commands (go build,
# go vet, go test, empty gofmt -l, headless outcomes) on push and PR; release
# workflow builds linux amd64 on v* tags and publishes a GitHub Release with the
# CHANGELOG section as notes; a build stamped v0.1.0 prints 0.1.0; CHANGELOG.md
# has the 0.1.0 section; README covers install, keys, headless, level source +
# licence. (Resize-while-playing is verified by hand — openloop play has no
# resize step — see NOTES.md.)
set -e
cd "$(dirname "$0")/../.."
trap 'rm -f qwenban' EXIT

fail() { echo "FAIL: $1"; exit 1; }

[ -f .github/workflows/ci.yml ] || fail "ci.yml missing"
grep -q 'push:' .github/workflows/ci.yml || fail "ci.yml not on push"
grep -q 'pull_request:' .github/workflows/ci.yml || fail "ci.yml not on pull_request"
grep -q 'go build' .github/workflows/ci.yml || fail "ci.yml: no go build"
grep -q 'go vet' .github/workflows/ci.yml || fail "ci.yml: no go vet"
grep -q 'go test ./...' .github/workflows/ci.yml || fail "ci.yml: no go test"
grep -q 'gofmt -l' .github/workflows/ci.yml || fail "ci.yml: no gofmt check"
grep -q -- '--headless' .github/workflows/ci.yml || fail "ci.yml: no headless outcomes"

[ -f .github/workflows/release.yml ] || fail "release.yml missing"
grep -q "v\*" .github/workflows/release.yml || fail "release.yml: no v* tag trigger"
grep -q 'amd64' .github/workflows/release.yml || fail "release.yml: no linux amd64 build"
grep -q 'CHANGELOG' .github/workflows/release.yml || fail "release.yml: no CHANGELOG notes"
grep -q 'action-gh-release' .github/workflows/release.yml || fail "release.yml: no GitHub Release publish"

go build -ldflags "-X main.version=0.1.0" -o qwenban .
out=$(./qwenban --version)
[ "$out" = "0.1.0" ] || fail "--version printed $out, want 0.1.0"

grep -q '^## 0.1.0' CHANGELOG.md || fail "CHANGELOG.md has no 0.1.0 section"

[ -f README.md ] || fail "README.md missing"
grep -q 'go build -o qwenban' README.md || fail "README: no install instructions"
grep -q 'headless' README.md || fail "README: no headless section"
grep -qi 'boxoban' README.md || fail "README: level source not named"
grep -qi 'apache' README.md || fail "README: licence not named"

echo "m5: OK"