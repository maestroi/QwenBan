#!/bin/sh
# verify.sh — the repo's own checks: build, vet, gofmt, tests.
# Goal acceptance checks (headless play, reference compares) live in plan items, not here.
set -e
cd "$(dirname "$0")"

if ! ls ./*.go >/dev/null 2>&1; then
	echo "verify: no .go files yet — skipping Go checks (bootstrap state)"
	exit 0
fi

go build ./...
go vet ./...

fmt_bad=$(gofmt -l .)
if [ -n "$fmt_bad" ]; then
	echo "verify: gofmt found unformatted files:"
	echo "$fmt_bad"
	exit 1
fi

go test ./...

echo "verify: OK"