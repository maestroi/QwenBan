#!/bin/sh
# M2 — Headless play, level 1 = puzzle 0 of the pinned 000.txt (downloaded fresh).
#   --moves u: the $ above @ is pushed up one cell, 10 board rows + "not solved", exit 0
#              (expected board derived from the reference rows, not from our output);
#   --moves d: into a wall, prints puzzle 0 unchanged + "not solved", exit 0;
#   --moves x: one error line, exit 1.
set -eu
cd "$(dirname "$0")/.."
REF_URL="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt"
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

go build -o "$TMP/qb" . || { echo "M2 FAIL: go build"; exit 1; }
curl -sf "$REF_URL" -o "$TMP/000.txt" || { echo "M2 FAIL: cannot fetch pinned 000.txt"; exit 1; }
awk '/^;[[:space:]]*[0-9]+/{p=($2==0);next} p&&length($0)>0' "$TMP/000.txt" > "$TMP/p0.txt"
[ "$(wc -l < "$TMP/p0.txt")" -eq 10 ] || { echo "M2 FAIL: reference puzzle 0 is not 10 rows"; exit 1; }

# Expected board after one up-push, derived from the reference rows:
# find @ at (r,c); require $ at (r-1,c) and floor/goal at (r-2,c); swap them in.
cat > "$TMP/pushup.awk" <<'AWK'
{ row[NR] = $0 }
END {
	n = NR; r = 0
	for (i = 1; i <= n; i++) { p = index(row[i], "@"); if (p) { r = i; c = p } }
	if (r < 2) { print "NO-PLAYER-OR-EDGE"; exit 1 }
	if (substr(row[r-1], c, 1) != "$") { print "NO-BOX-ABOVE"; exit 1 }
	t = substr(row[r-2], c, 1)
	if (t != " " && t != ".") { print "NO-FREE-TARGET"; exit 1 }
	for (i = 1; i <= n; i++) {
		line = row[i]
		if (i == r-2) line = substr(line, 1, c-1) "$" substr(line, c+1)
		if (i == r-1) line = substr(line, 1, c-1) "@" substr(line, c+1)
		if (i == r)   line = substr(line, 1, c-1) " " substr(line, c+1)
		print line
	}
}
AWK
awk -f "$TMP/pushup.awk" "$TMP/p0.txt" > "$TMP/p0u.txt" || { echo "M2 FAIL: cannot derive expected u-push board from reference"; exit 1; }

cmp_case() { # cmp_case <moves> <expected-board-file>
	out="$("$TMP/qb" --headless --level 1 --moves "$1" 2>&1)" && rc=0 || rc=$?
	[ "$rc" -eq 0 ] || { echo "M2 FAIL: --moves $1 exit $rc, want 0"; exit 1; }
	printf '%s\n' "$out" > "$TMP/got.txt"
	{ cat "$2"; echo "not solved"; } > "$TMP/want.txt"
	cmp -s "$TMP/got.txt" "$TMP/want.txt" || {
		echo "M2 FAIL: --moves $1 output differs from reference-derived board:"
		/home/openloop/.local/bin/openloop firstdiff "$TMP/got.txt" "$TMP/want.txt" 3 || true
		exit 1; }
}
cmp_case d "$TMP/p0.txt"
cmp_case u "$TMP/p0u.txt"

out="$("$TMP/qb" --headless --level 1 --moves x 2>&1)" && rc=0 || rc=$?
[ "$rc" -eq 1 ] || { echo "M2 FAIL: --moves x exit $rc, want 1"; exit 1; }
lines=$(printf '%s\n' "$out" | grep -c '[^ ]' || true)
[ "$lines" -eq 1 ] || { echo "M2 FAIL: --moves x printed $lines non-empty lines, want 1: $out"; exit 1; }
case "$out" in *panic*|*goroutine*) echo "M2 FAIL: --moves x panicked: $out"; exit 1 ;; esac
echo "M2 OK"
