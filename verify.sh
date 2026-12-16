#!/bin/sh
# Gate for every increment: the repo's own build, vet, tests, formatter.
# Acceptance checks from GOAL.md live in the plan's items, not here.
set -eu
cd "$(dirname "$0")"
export PATH="/usr/local/go/bin:$PATH"

# Nothing to check until Go sources exist (fresh repo bootstrap).
if [ -z "$(find . -name '*.go' -not -path './.git/*' -print -quit)" ]; then
    echo "verify: no Go sources yet -- nothing to check"
    exit 0
fi

tmpbin=$(mktemp -d)
trap 'rm -rf "$tmpbin"' EXIT

echo "verify: go build"
go build -o "$tmpbin/qwenban" .

echo "verify: go vet ./..."
go vet ./...

echo "verify: go test ./..."
go test ./...

echo "verify: gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
    echo "verify: FAIL -- gofmt -l reports:"
    echo "$unformatted"
    exit 1
fi

echo "verify: OK"