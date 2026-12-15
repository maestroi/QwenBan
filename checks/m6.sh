#!/bin/sh
# M6 — every solution solve prints replays to "solved" through the real rules
# engine: file levels via the headless file mode (qwenban --headless --file
# FILE --moves SOL, contract defined here), built-in levels 1-10 via
# --headless --level N --moves SOL (levels/000.txt puzzle N-1 is the same
# pinned unfiltered file, so the unfiltered solutions replay on the embedded
# levels; if the files ever differ, the built-in level is extracted and solved
# fresh). Last line of every replay must be exactly "solved". Fails until the
# milestone is met.
set -eu
cd "$(dirname "$0")/.."
TMP="$(mktemp -d)"; trap 'rm -rf "$TMP"' EXIT

BASE="https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409"
mkdir -p testdata
for pair in "unfiltered unfiltered/test/000.txt boxoban-unfiltered-000.txt" "hard hard/000.txt boxoban-hard-000.txt"; do
	set -- $pair
	SRC="testdata/$3"
	[ -f "$SRC" ] || curl -fsS "$BASE/$2" -o "$SRC" || { echo "M6 FAIL: fetch $SRC"; exit 1; }
	i=0
	while [ "$i" -lt 10 ]; do
		awk -v want="$i" '
			/^;/ { inlvl = ($2 == want); next }
			inlvl && NF { print }
		' "$SRC" > "testdata/$1-$i.xsb"
		[ "$(wc -l < "testdata/$1-$i.xsb")" -eq 10 ] || { echo "M6 FAIL: $1 puzzle $i split is not 10 rows"; exit 1; }
		i=$((i + 1))
	done
done

go build -o "$TMP/qb" . || { echo "M6 FAIL: go build"; exit 1; }

# replay FILE SOL: headless on the level text, last line must be "solved".
replay() {
	out="$(timeout 30 "$TMP/qb" --headless --file "$1" --moves "$2" 2>&1)" && rc=0 || rc=$?
	[ "$rc" -eq 0 ] || { echo "M6 FAIL: replay $1 exit $rc: $out"; exit 1; }
	[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "M6 FAIL: replay $1 last line: $(printf '%s\n' "$out" | tail -1)"; exit 1; }
}
solve() {
	out="$(timeout 30 "$TMP/qb" solve "$1" 2>&1)" && rc=0 || rc=$?
	[ "$rc" -eq 0 ] || { echo "M6 FAIL: solve $1 exit $rc: $out"; exit 1; }
	printf '%s\n' "$out" | grep -Eq '^[lurdLURD ]+$' && [ -n "$(printf '%s' "$out" | tr -d ' ')" ] || { echo "M6 FAIL: solve $1: $out"; exit 1; }
	printf '%s\n' "$out" | tail -1
}

printf '#####\n#@$.# \n#####\n' > "$TMP/wiki.xsb"
replay "$TMP/wiki.xsb" "$(solve "$TMP/wiki.xsb")"

for set in unfiltered hard; do
	i=0
	while [ "$i" -lt 10 ]; do
		replay "testdata/$set-$i.xsb" "$(solve "testdata/$set-$i.xsb")"
		i=$((i + 1))
	done
done

# Built-in levels 1-10 through the embedded-levels engine.
[ -f levels/000.txt ] || { echo "M6 FAIL: levels/000.txt missing"; exit 1; }
if cmp -s levels/000.txt testdata/boxoban-unfiltered-000.txt; then
	N=1
	while [ "$N" -le 10 ]; do
		sol="$(solve "testdata/unfiltered-$((N - 1)).xsb")"
		out="$(timeout 30 "$TMP/qb" --headless --level "$N" --moves "$sol" 2>&1)" && rc=0 || rc=$?
		[ "$rc" -eq 0 ] || { echo "M6 FAIL: --headless --level $N exit $rc: $out"; exit 1; }
		[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "M6 FAIL: --headless --level $N last line: $(printf '%s\n' "$out" | tail -1)"; exit 1; }
		N=$((N + 1))
	done
else
	N=1
	while [ "$N" -le 10 ]; do
		awk -v want="$((N - 1))" '
			/^;/ { inlvl = ($2 == want); next }
			inlvl && NF { print }
		' levels/000.txt > "$TMP/builtin-$N.xsb"
		sol="$(solve "$TMP/builtin-$N.xsb")"
		replay "$TMP/builtin-$N.xsb" "$sol"
		out="$(timeout 30 "$TMP/qb" --headless --level "$N" --moves "$sol" 2>&1)" && rc=0 || rc=$?
		[ "$rc" -eq 0 ] || { echo "M6 FAIL: --headless --level $N exit $rc: $out"; exit 1; }
		[ "$(printf '%s\n' "$out" | tail -1)" = "solved" ] || { echo "M6 FAIL: --headless --level $N last line: $(printf '%s\n' "$out" | tail -1)"; exit 1; }
		N=$((N + 1))
	done
fi

echo "M6 OK"
