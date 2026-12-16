#!/bin/sh
# M7 — Bad files error cleanly: a file with no level, a level not closed by
# walls, or boxes != goals gives one non-blank line naming file (and level),
# exit 1, never a panic — for both solve and play.
set -e
cd "$(dirname "$0")/.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

fail() { echo "FAIL: $1"; exit 1; }

d=$(mktemp -d)
trap 'rm -f qwenban; rm -rf "$d"' EXIT

: > "$d/empty.xsb"
printf '#####\n#@$. \n#####\n' > "$d/open.xsb"
printf '######\n#@ $ #\n#    #\n######\n' > "$d/mismatch.xsb"

bad() { # $1 = subcommand, $2 = file, $3 = substring the line must name
  rc=0
  out=$(./qwenban "$1" "$2" 2>&1) || rc=$?
  [ "$rc" -eq 1 ] || fail "qwenban $1 $2 exit $rc, want 1"
  lines=$(printf '%s\n' "$out" | grep -c '[^ ]' || true)
  [ "$lines" -eq 1 ] || { printf '%s\n' "$out"; fail "qwenban $1 $2 printed $lines lines, want 1"; }
  case "$out" in
    *"$3"*) ;;
    *) printf '%s\n' "$out"; fail "qwenban $1 $2 does not name: $3" ;;
  esac
  case "$out" in *panic*) fail "panic on qwenban $1 $2" ;; esac
}

bad solve "$d/empty.xsb" empty.xsb
bad play "$d/empty.xsb" empty.xsb
bad solve "$d/open.xsb" open.xsb
bad play "$d/open.xsb" "level 1"
bad solve "$d/mismatch.xsb" mismatch.xsb
bad play "$d/mismatch.xsb" "level 1"

echo "m7: OK"