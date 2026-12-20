#!/bin/sh
# M7: an empty/no-level file, a level not closed by walls, and
# a level whose box and goal counts differ each give, via
# `play` and `solve`, a single-line error naming the file and
# the level, exit code 1, and no panic.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
printf '' > "$tmp/empty.xsb"
printf '#####\n#@$. \n#####\n' > "$tmp/open.xsb"
printf '#####\n#@$#\n#####\n' > "$tmp/mismatch.xsb"
printf '#####\n# $#\n#####\n' > "$tmp/noplayer.xsb"
for f in empty.xsb open.xsb mismatch.xsb noplayer.xsb; do
    for cmd in play solve; do
        "$tmp/qwenban" "$cmd" "$tmp/$f" >"$tmp/out" 2>"$tmp/err" && code=0 || code=$?
        [ "$code" = 1 ] || { echo "v2-m7: $cmd $f exit $code, want 1"; exit 1; }
        [ "$(wc -l < "$tmp/err")" = 1 ] || { echo "v2-m7: $cmd $f printed $(wc -l < "$tmp/err") stderr lines, want 1: $(cat "$tmp/err")"; exit 1; }
        case "$(cat "$tmp/err")" in
            *"$f"*"level"*) ;;
            *) echo "v2-m7: $cmd $f error does not name file and level: $(cat "$tmp/err")"; exit 1 ;;
        esac
        if grep -Eq 'panic|goroutine' "$tmp/err" "$tmp/out"; then
            echo "v2-m7: $cmd $f produced panic output"; exit 1
        fi
    done
done
# A bad second level is named as level 2.
printf '%s\n' '#####' '#@$.#' '#####' '' '#####' '#@$. ' '#####' > "$tmp/second-bad.xsb"
for cmd in solve play; do
    "$tmp/qwenban" "$cmd" "$tmp/second-bad.xsb" >"$tmp/out" 2>"$tmp/err" && code=0 || code=$?
    [ "$code" = 1 ] && grep -q 'level 2' "$tmp/err" \
        || { echo "v2-m7: $cmd second-bad exit $code err=$(cat "$tmp/err")"; exit 1; }
done
echo "v2-m7: OK"
