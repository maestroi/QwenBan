#!/bin/sh
# verify.sh - gate for qwenban: format, build, vet and test the repo's own code.
# Runs only what the repo itself contains; no goal acceptance checks here.
set -e

cd "$(dirname "$0")"

# Go is installed here; keep it on PATH even in a bare shell.
PATH="/usr/local/go/bin:$PATH"
export PATH

# Greenfield pass: before the first Go code increment there is nothing to check.
if [ -z "$(find . -path ./.git -prune -o -type f -name '*.go' -print -quit)" ]; then
	echo "verify: no .go files yet, nothing to build or test"
	exit 0
fi

# Formatting: gofmt -l must print nothing.
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
	echo "verify: these files need gofmt -w:" >&2
	printf '%s\n' "$unformatted" >&2
	exit 1
fi

# Build: compile every package into a temp dir so no build output is left in
# the repo. (`go build ./...` writes a binary into the cwd when the pattern is
# a single main package, so main packages go through -o <dir>/.)
tmpdir="$(mktemp -d)"
trap 'rm -rf "$tmpdir"' EXIT HUP INT TERM
mkdir -p "$tmpdir/bin"

if go list -f '{{if eq .Name "main"}}{{.ImportPath}}{{end}}' ./... | grep -q .; then
	go build -o "$tmpdir/bin/" ./...
else
	go build ./...
fi

# Build the root binary the way the goal's command does, also into temp.
if [ "$(go list -f '{{.Name}}' . 2>/dev/null || true)" = "main" ]; then
	go build -o "$tmpdir/qwenban" .
fi

# Vet and the repo's own tests.
go vet ./...
go test ./...
