#!/bin/sh
# m7: bad files error cleanly — an empty file, a level not closed by walls
# and one with boxes != goals each give exactly one line naming the file
# and the level, exit 1, never a panic, for both "solve" and "play".
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
: > "$tmp/empty.xsb"
printf '#####\n#@   \n#####\n' > "$tmp/open.xsb"
printf '######\n#@ $ . .#\n######\n' > "$tmp/mismatch.xsb"
fail=0
for f in empty open mismatch; do
	for cmd in solve play; do
		out=$("$tmp/qwenban" "$cmd" "$tmp/$f.xsb" 2>&1) && rc=0 || rc=$?
		lines=$(printf '%s\n' "$out" | grep -c '' || true)
		case "$out" in *panic*) fail=1 ;; esac
		if [ $rc -ne 0 ] && printf '%s' "$out" | grep -q "$f.xsb"; then :; else fail=1; fi
		if [ $rc -ne 1 ] || [ "$lines" -ne 1 ]; then fail=1; fi
		if [ $fail -eq 1 ]; then
			echo "m7 FAIL: $cmd $f.xsb: rc=$rc lines=$lines out=$out"
			exit 1
		fi
	done
done
echo "m7 OK: empty / open-border / boxes!=goals each: solve and play -> one line naming the file, exit 1, no panic"