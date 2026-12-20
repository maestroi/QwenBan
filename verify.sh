#!/bin/sh
# verify.sh — gate for every increment.
#
# Runs only the repo's own checks: gofmt, go build, go vet, go test.
# Deliberately excludes goal acceptance checks (headless outcomes on
# specific levels, level fidelity vs. Boxoban, terminal behaviour):
# those fail until the last milestone and belong to plan items / the gate.
set -e

cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
    echo "verify: go not found in PATH (Go 1.27 required)" >&2
    exit 1
fi
echo "verify: $(go version)"

# Format check: gofmt -l exits 0 even when it lists files, so test its output.
# Find source files excluding .git; with no source yet this is trivially clean.
go_files=$(find . -path ./.git -prune -o -name '*.go' -type f -print)
if [ -n "$go_files" ]; then
    unformatted=$(gofmt -l $go_files)
    if [ -n "$unformatted" ]; then
        echo "verify: gofmt -l lists unformatted files:" >&2
        echo "$unformatted" >&2
        exit 1
    fi
    echo "verify: gofmt clean"
else
    echo "verify: no Go source files yet; skipping build/vet/test"
    exit 0
fi

# Source exists but no module: a broken state, not an empty repo.
if [ ! -f go.mod ]; then
    echo "verify: *.go files present but no go.mod at repo root" >&2
    exit 1
fi

# Build the root package (the GOAL build command) to a temp file so no
# binary is left in the repo; `go build ./...` without -o would drop one.
tmp=$(mktemp -d /tmp/opencode/qwenban-verify.XXXXXX 2>/dev/null || mktemp -d)
trap 'rm -rf "$tmp"' EXIT INT TERM
echo "verify: go build -o $tmp/qwenban ."
go build -o "$tmp/qwenban" .

echo "verify: go vet ./..."
go vet ./...

echo "verify: go test ./..."
go test ./...

echo "verify: OK"
