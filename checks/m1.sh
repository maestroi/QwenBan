#!/bin/sh
# m1: builds and prints version — `go build -o qwenban .` succeeds;
# ./qwenban --version prints one version line (0.1.0), exit 0.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
out=$("$tmp/qwenban" --version)
rc=$?
if [ $rc -ne 0 ]; then
	echo "m1 FAIL: --version exit $rc"
	exit 1
fi
lines=$(printf '%s\n' "$out" | wc -l)
if [ "$out" != "0.1.0" ] || [ "$lines" -ne 1 ]; then
	echo "m1 FAIL: --version printed $lines line(s): $out"
	exit 1
fi
echo "m1 OK: build succeeded, --version prints 0.1.0 (exit 0)"