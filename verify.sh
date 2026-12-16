#!/bin/sh
# verify.sh — qwenban's own build/check + tests gate.
# Runs only what the code itself contains: gofmt, go vet, go test, go build.
# Goal-acceptance checks (headless play, Boxoban level contents, TUI behavior)
# belong to the plan items / CHECKS.md, not here: they fail until the last
# milestone and would fail every increment.
set -e

cd "$(dirname "$0")"

# Nothing to check until the repo has Go sources.
if [ -z "$(find . -name '*.go' -not -path './.git/*' -print -quit)" ]; then
	echo "verify: no Go sources yet; nothing to build or test."
	exit 0
fi

command -v go >/dev/null 2>&1 || { echo "verify: go not found in PATH" >&2; exit 1; }
echo "verify: $(go version)"

if command -v gofmt >/dev/null 2>&1; then
	GOFMT=gofmt
else
	GOFMT="$(go env GOROOT)/bin/gofmt"
fi

echo "== gofmt (must list nothing) =="
unformatted="$("$GOFMT" -l .)"
if [ -n "$unformatted" ]; then
	echo "verify: not gofmt'd:" >&2
	echo "$unformatted" >&2
	exit 1
fi
echo "verify: gofmt ok"

echo "== go vet =="
go vet ./...

echo "== go test =="
go test ./...

echo "== go build =="
go build ./...
# go build ./... can drop a binary in the repo root; never commit it.
rm -f ./qwenban

echo "verify: ok"
