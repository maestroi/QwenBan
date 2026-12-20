#!/bin/sh
# M8: CI and release workflows exist (no merge or tag needed); a local build
# carrying version 0.1.0 makes --version print 0.1.0; README documents
# install, keys, headless, level source and licence.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || { echo "m8: build failed"; exit 1; }

./qwenban --version | grep -q '0\.1\.0' || { echo "m8: --version does not print 0.1.0"; exit 1; }

# CI workflow: push and PR, build/vet/test/gofmt/headless
grep -q 'pull_request' .github/workflows/ci.yml || { echo "m8: ci.yml lacks pull_request"; exit 1; }
grep -q 'go build' .github/workflows/ci.yml || { echo "m8: ci.yml lacks go build"; exit 1; }
grep -q 'go vet' .github/workflows/ci.yml || { echo "m8: ci.yml lacks go vet"; exit 1; }
grep -q 'go test' .github/workflows/ci.yml || { echo "m8: ci.yml lacks go test"; exit 1; }
grep -q 'gofmt -l' .github/workflows/ci.yml || { echo "m8: ci.yml lacks gofmt -l"; exit 1; }
grep -q 'headless' .github/workflows/ci.yml || { echo "m8: ci.yml lacks headless checks"; exit 1; }

# release workflow: v* tag, linux/amd64 build, Release with CHANGELOG notes
grep -q "tags: \['v\*'\]" .github/workflows/release.yml || { echo "m8: release.yml lacks v* tag trigger"; exit 1; }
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