#!/bin/sh
# verify.sh — the repo's own gate for every increment: build, vet, test,
# format. It runs only what the code itself contains; acceptance checks
# (checks/*.sh, GOAL.md success criteria) belong to the plan's items, not here.
set -eu
cd "$(dirname "$0")"

# Nothing to check until the repo has Go code.
if ! find . -name '*.go' -not -path './.git/*' | grep -q .; then
	if [ -f go.mod ]; then
		echo "verify: go.mod present but no .go files — nothing to build or test"
	else
		echo "verify: no Go code yet — nothing to build or test"
	fi
	exit 0
fi

# Go code without a module is a broken state.
if [ ! -f go.mod ]; then
	echo "verify: .go files exist but no go.mod" >&2
	exit 1
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

echo "== go build =="
go build -o "$tmp/" ./...

echo "== go vet =="
go vet ./...

echo "== go test =="
go test ./...

echo "== gofmt =="
bad=$(gofmt -l .)
if [ -n "$bad" ]; then
	echo "verify: gofmt -l lists unformatted files:" >&2
	echo "$bad" >&2
	exit 1
fi

echo "verify: OK"
