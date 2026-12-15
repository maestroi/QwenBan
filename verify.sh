#!/bin/sh
# Gate for every increment: runs only what the repo's own code contains
# (format check, vet, build, tests). Acceptance checks from GOAL.md belong
# to the plan's checks / `openloop gate`, never here.
set -e
cd "$(dirname "$0")"

TMP="$(mktemp -d)"
trap 'rm -rf "$TMP"' EXIT

# Bootstrap state: no Go sources yet, so nothing of the code's own to run.
if [ -z "$(find . -name '*.go' -not -path './.git/*' -print -quit)" ]; then
	echo "verify: no Go sources yet — nothing to build, vet, or test."
	exit 0
fi

if [ ! -f go.mod ]; then
	echo "verify: Go sources exist but go.mod is missing" >&2
	exit 1
fi

echo "== gofmt =="
bad="$(gofmt -l .)"
if [ -n "$bad" ]; then
	echo "gofmt: unformatted files:" >&2
	echo "$bad" >&2
	exit 1
fi

echo "== go vet =="
go vet ./...

echo "== go build =="
mkdir -p "$TMP/bin"
# -o to a directory keeps the binary out of the repo (never commit build output).
go build -o "$TMP/bin" ./...

echo "== go test =="
go test ./...

echo "verify: OK"
