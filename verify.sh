#!/bin/sh
# verify.sh — the repo's own gate: build + vet + tests + gofmt.
# Runs only what the code itself contains; never GOAL.md acceptance checks
# (headless play, level data, terminal behaviour) — those belong to plan items.
set -e
cd "$(dirname "$0")"

# Fresh tree, no Go module yet: nothing to build, vet, test or format.
if [ ! -f go.mod ]; then
	echo "verify: no go.mod yet — nothing to build or test; gate passes vacuously"
	exit 0
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "verify: go build -o $tmp/qwenban . (GOAL's build command, output outside the tree)"
go build -o "$tmp/qwenban" .

echo "verify: go build ./..."
go build ./...

echo "verify: go vet ./..."
go vet ./...

echo "verify: go test ./..."
go test ./...

# gofmt gate: gofmt -l exits 0 even when it lists files, so check the output.
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "verify: FAIL — unformatted files (run gofmt -w):" >&2
	echo "$unformatted" >&2
	exit 1
fi

echo "verify: OK"