#!/bin/sh
# verify.sh — the repo's own gate: build, vet, gofmt, tests.
# Goal acceptance checks (playthroughs, headless outcomes, level-data compares)
# belong to the plan items, NOT here.
set -e
cd "$(dirname "$0")"

# Repo is docs-only until go.mod exists: nothing to build, vet or test yet.
if [ ! -f go.mod ]; then
	echo "verify: no go.mod yet — nothing to build or test"
	exit 0
fi

# Build into a temp dir so no binary (qwenban) is left in the tree.
tmpbin=$(mktemp -d)
trap 'rm -rf "$tmpbin"' EXIT

echo "== go build ./... =="
go build -o "$tmpbin" ./...

echo "== go vet ./... =="
go vet ./...

echo "== gofmt -l . =="
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
	echo "FAIL: not gofmt-clean:"
	printf '%s\n' "$unformatted"
	exit 1
fi

echo "== go test ./... =="
go test ./...

echo "verify: OK"
