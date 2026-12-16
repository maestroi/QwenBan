#!/bin/sh
# m1 — M1: builds, verify.sh passes, --version prints a version string.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
./verify.sh
out="$("$tmp/qwenban" --version)"
if [ -z "$out" ]; then
    echo "m1: FAIL: --version printed nothing" >&2
    exit 1
fi
echo "m1: OK (version: $out)"