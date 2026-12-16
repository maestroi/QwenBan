#!/bin/sh
# M3 — Solve the Boxoban sets: the first ten of unfiltered/test/000.txt and of
# hard/000.txt (vendored pinned copies, REFERENCES.md), each puzzle written to
# its own .xsb, each solved by qwenban solve in seconds not minutes (one line
# of l u r d, exit 0) and every printed solution replayed headless ends
# "solved". Exits 0 exactly when all twenty do.
set -e
cd "$(dirname "$0")/.."

go build -o qwenban .
trap 'rm -f qwenban' EXIT

fail() { echo "FAIL: $1"; exit 1; }

d=$(mktemp -d)
trap 'rm -f qwenban; rm -rf "$d"' EXIT

# split SOURCE OUTDIR: the first ten puzzles as board rows in OUTDIR/pNN.xsb
# (titles "; N" and blank separators dropped).
split() {
  awk -v out="$2" '
    BEGIN { p = -1; cnt = 0 }
    /^; / { next }
    $0 == "" { cnt = 0; next }
    cnt == 0 && p < 10 { p++ }
    cnt < 10 && p < 10 { print > sprintf("%s/p%02d.xsb", out, p); cnt++ }
  ' "$1"
}

for set in 000 hard-000; do
  mkdir -p "$d/$set"
  split "internal/levels/testdata/$set.txt" "$d/$set"
  n=$(find "$d/$set" -name 'p*.xsb' | wc -l)
  [ "$n" -eq 10 ] || fail "$set: $n puzzles split, want 10"
  for f in "$d/$set"/p*.xsb; do
    start=$(date +%s)
    rc=0
    sol=$(./qwenban solve "$f" 2>&1) || rc=$?
    el=$(( $(date +%s) - start ))
    [ "$rc" -eq 0 ] || { printf '%s\n' "$sol"; fail "solve $f exit $rc, want 0"; }
    [ -n "$sol" ] || fail "solve $f printed nothing"
    case "$sol" in *[!LlUuDdRr]*) fail "solve $f printed non-moves: $sol" ;; esac
    [ "$el" -le 60 ] || fail "solve $f took ${el}s, want seconds"
    last=$(./qwenban play "$f" --level 1 --moves "$sol" --headless | tail -n 1)
    [ "$last" = "solved" ] || fail "replay $f ends: $last"
  done
done

echo "m3: OK"