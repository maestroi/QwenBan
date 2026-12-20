#!/bin/sh
# M8: CI and release workflows exist (no merge or tag needed); a local build
# prints its manifest version via --version; README documents install, keys,
# headless, level source and licence.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || { echo "m8: build failed"; exit 1; }

# the local build prints the manifest version (0.1.0 when written, whatever
# main.go carries now)
VER=$(sed -n 's/^var version = "\(.*\)"$/\1/p' main.go)
[ -n "$VER" ] || { echo "m8: no version in main.go"; exit 1; }
./qwenban --version | grep -q "$VER" || { echo "m8: --version does not print the manifest version $VER"; exit 1; }

# CI workflow: push and PR, ./verify.sh (build/vet/gofmt/test) + headless
grep -q 'pull_request' .github/workflows/ci.yml || { echo "m8: ci.yml lacks pull_request"; exit 1; }
grep -q './verify.sh' .github/workflows/ci.yml || { echo "m8: ci.yml lacks ./verify.sh"; exit 1; }
grep -q 'headless' .github/workflows/ci.yml || { echo "m8: ci.yml lacks headless checks"; exit 1; }

# release workflow: v* tag, tag/manifest agreement, linux/amd64 build, Release with CHANGELOG notes
grep -q "tags: \['v\*'\]" .github/workflows/release.yml || { echo "m8: release.yml lacks v* tag trigger"; exit 1; }
grep -q 'main.go' .github/workflows/release.yml || { echo "m8: release.yml lacks tag/manifest version check"; exit 1; }
grep -q 'GOARCH=amd64' .github/workflows/release.yml || { echo "m8: release.yml lacks linux/amd64 build"; exit 1; }
grep -q 'gh release create' .github/workflows/release.yml || { echo "m8: release.yml lacks release publish"; exit 1; }
grep -q 'CHANGELOG.md' .github/workflows/release.yml || { echo "m8: release.yml lacks CHANGELOG notes"; exit 1; }

# README: install, run, keys, headless, level source and licence
grep -q 'go build -o qwenban' README.md || { echo "m8: README lacks install/build"; exit 1; }
grep -qi 'headless' README.md || { echo "m8: README lacks headless docs"; exit 1; }
grep -qi 'boxoban' README.md || { echo "m8: README lacks level source"; exit 1; }
grep -qi 'apache' README.md || { echo "m8: README lacks licence"; exit 1; }
grep -q 'undo' README.md && grep -q 'restart' README.md || { echo "m8: README lacks keys"; exit 1; }

echo "m8: OK"