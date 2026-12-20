#!/bin/sh
# M2: --level 0, --level 101 and an unknown flag each print exactly one
# line and exit 1, with no panic or stack trace.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
for args in "--level 0" "--level 101" "--bogus" "--level abc"; do
    # shellcheck disable=SC2086
    "$tmp/qwenban" $args >"$tmp/out" 2>"$tmp/err" && code=0 || code=$?
    [ "$code" = 1 ] || { echo "m2: $args exit $code, want 1"; exit 1; }
    lines=$(wc -l < "$tmp/err")
    [ "$lines" = 1 ] || { echo "m2: $args printed $lines stderr lines, want 1: $(cat "$tmp/err")"; exit 1; }
    if grep -Eq 'panic|goroutine' "$tmp/err" "$tmp/out"; then
        echo "m2: $args produced panic output"; exit 1
    fi
done
echo "m2: OK"
