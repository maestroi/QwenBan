#!/bin/sh
# verify.sh — the gate every increment must pass.
# Runs only what the repo's own code contains: gofmt, go vet, go build, go test.
# Acceptance checks (headless play, level compares, TUI scripts) belong to plan
# items, not here. Exits non-zero on any failure.
set -e
cd "$(dirname "$0")"

if ! command -v go >/dev/null 2>&1; then
    echo "verify.sh: FAIL: go not found in PATH" >&2
    exit 1
fi

# Bootstrap state: no Go source yet, nothing to build or test.
if [ -z "$(find . -name '*.go' -not -path './.git/*' -print -quit)" ]; then
    echo "verify.sh: no Go source files yet; nothing to check."
    exit 0
fi

echo "==> gofmt -l ."
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
    echo "verify.sh: FAIL: unformatted files (run gofmt -w .):" >&2
    echo "$unformatted" >&2
    exit 1
fi

echo "==> go vet ./..."
go vet ./...

echo "==> go build -o <tmp>/qwenban ."
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT
go build -o "$tmpdir/qwenban" .

echo "==> go test ./..."
go test ./...

echo "verify.sh: OK"