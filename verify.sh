#!/bin/sh
# qwenban gate: the repo's own checks only — gofmt, go vet, go build, go test.
# Goal acceptance checks (headless play, level fidelity vs Boxoban, TUI runs)
# belong to the plan items, NOT here: they fail until the last milestone.
set -e
cd "$(dirname "$0")"

echo "==> gofmt"
unformatted=$(gofmt -l .)
if [ -n "$unformatted" ]; then
  echo "FAIL: gofmt needed on:" >&2
  echo "$unformatted" >&2
  exit 1
fi

echo "==> go vet"
go vet ./...

echo "==> go build"
go build -o qwenban .
rm -f qwenban

echo "==> go test"
go test ./...

echo "verify.sh: OK"