#!/bin/sh
# verify.sh — the repo's own gate: format check, vet, build, tests.
# Runs only what the code itself contains; goal acceptance checks live in the plan's items.
set -e
cd "$(dirname "$0")"

# Nothing to build or test until Go sources exist (fresh repo).
if [ -z "$(find . -name '*.go' -not -path './.git/*' -print -quit)" ]; then
    echo "verify: no Go sources yet; nothing to build, vet, or test"
    exit 0
fi

echo "== gofmt =="
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
    echo "gofmt needed on:" >&2
    echo "$unformatted" >&2
    exit 1
fi

echo "== go vet =="
go vet ./...

echo "== go build =="
go build ./...

echo "== go test =="
go test ./...

echo "verify: OK"