#!/bin/sh
# verify.sh — the increment gate for qwenban.
# Runs ONLY what the repo's own code contains: gofmt, go vet, go build, go test.
# GOAL.md's acceptance checks (headless pass/fail messages, Boxoban reference
# compares, end-state outputs) belong to the plan's items, not here — they fail
# until the last milestone and would sink every earlier increment.
set -e

cd "$(dirname "$0")"

export GOTOOLCHAIN=auto

# Nothing to build or test until the module exists (first increment adds it).
if [ ! -f go.mod ]; then
	echo "verify: no go.mod yet — no build/tests to run; gate passes."
	exit 0
fi

# 1. Format check: gofmt -l must print nothing.
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "verify: FAIL — gofmt reports unformatted files:" >&2
	echo "$unformatted" >&2
	exit 1
fi

# 2. Vet.
echo "verify: go vet ./..."
go vet ./...

# 3. Compile everything.
echo "verify: go build ./..."
go build ./...

# 4. The goal's build command, linked to a temp dir (binaries never committed).
tmpdir=$(mktemp -d)
trap 'rm -rf "$tmpdir"' EXIT
echo "verify: go build -o <tmp>/qwenban ."
go build -o "$tmpdir/qwenban" .

# 5. Tests.
echo "verify: go test ./..."
go test ./...

echo "verify: OK"