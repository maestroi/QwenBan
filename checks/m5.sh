#!/bin/sh
# m5 — M5: bad input errors cleanly: a one-line error and exit 1, never a
# panic, for --level 0, --level 101, --level abc, an unknown flag and a
# non-ludrLUDR move letter.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
fails=0
for args in "--level 0" "--level 101" "--level abc" "--bogus" "--headless --level 1 --moves x" "--headless"; do
    set +e
    # shellcheck disable=SC2086
    out="$("$tmp/qwenban" $args 2>&1)"
    code=$?
    set -e
    lines="$(printf '%s' "$out" | grep -c '' || true)"
    case "$out" in
    *panic* | *goroutine*)
        echo "m5: FAIL: '$args' panicked:" >&2
        echo "$out" >&2
        fails=$((fails + 1))
        continue
        ;;
    esac
    if [ "$code" != 1 ]; then
        echo "m5: FAIL: '$args' exited $code; want 1" >&2
        fails=$((fails + 1))
    fi
    if [ "$lines" != 1 ]; then
        echo "m5: FAIL: '$args' printed $lines lines; want 1:" >&2
        echo "$out" >&2
        fails=$((fails + 1))
    fi
done
if [ "$fails" != 0 ]; then
    exit 1
fi
echo "m5: OK"