#!/bin/sh
# Gate for every increment: repo's own build, vet, format check, tests.
set -e
cd "$(dirname "$0")"

if [ ! -f go.mod ]; then
  echo "verify: no go.mod yet (repo still empty) — nothing to build or test; OK"
  exit 0
fi

echo "== gofmt =="
out=$(gofmt -l .)
if [ -n "$out" ]; then
  echo "gofmt: unformatted files:" >&2
  echo "$out" >&2
  exit 1
fi

echo "== go vet =="
go vet ./...

echo "== go build =="
go build -o qwenban .

echo "== go test =="
go test ./...

rm -f qwenban
echo "verify: OK"