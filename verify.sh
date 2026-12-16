#!/bin/sh
# verify.sh — the repo's own gate: build, vet, test, gofmt.
# Only the code's own checks live here; GOAL.md acceptance checks
# (headless play, level correctness, terminal behaviour) belong to plan items.
set -e
cd "$(dirname "$0")"

# Nothing to verify until the Go module exists (the first increment bootstraps it).
if [ ! -f go.mod ]; then
	echo "verify: no go.mod yet — nothing to build or test"
	exit 0
fi

echo "verify: go build ./..."
go build ./...

echo "verify: go vet ./..."
go vet ./...

echo "verify: go test ./..."
go test ./...

echo "verify: gofmt -l ."
out=$(gofmt -l .)
if [ -n "$out" ]; then
	echo "FAIL: gofmt needed for:"
	echo "$out"
	exit 1
fi

echo "verify: OK"