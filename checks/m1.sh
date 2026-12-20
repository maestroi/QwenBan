#!/bin/sh
# M1: go build succeeds (Go 1.27) and --version exits 0 with a version line.
set -u
cd "$(dirname "$0")/.."
go version | grep -q 'go1\.27\.' || { echo "m1: go is not 1.27: $(go version)"; exit 1; }
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || { echo "m1: build failed"; exit 1; }
out=$("$tmp/qwenban" --version) || { echo "m1: --version exit non-zero"; exit 1; }
printf '%s\n' "$out" | grep -Eq '^qwenban [^ ]+$' || { echo "m1: bad version output: $out"; exit 1; }
echo "m1: OK ($out)"
