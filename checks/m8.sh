#!/bin/sh
# m8: version 0.2.0 proven — the built binary prints 0.2.0, CHANGELOG.md
# has a "## 0.2.0" section, .github/workflows/release.yml builds the
# linux/amd64 binary on v* tags (read, never pushed), and the README
# documents the solver, hints, own level files and progress.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
go build -o "$tmp/qwenban" .
out=$("$tmp/qwenban" --version) && rc=0 || rc=$?
lines=$(printf '%s\n' "$out" | grep -c '')
if [ $rc -ne 0 ] || [ "$out" != "0.2.0" ] || [ "$lines" -ne 1 ]; then
	echo "m8 FAIL: --version: rc=$rc out=$out lines=$lines"
	exit 1
fi
if ! grep -q '^## 0.2.0$' CHANGELOG.md; then
	echo "m8 FAIL: CHANGELOG.md has no '## 0.2.0' section"
	exit 1
fi
rel=.github/workflows/release.yml
if [ ! -f "$rel" ]; then
	echo "m8 FAIL: $rel does not exist"
	exit 1
fi
grep -q "tags:" "$rel" || {
	echo "m8 FAIL: $rel has no tag trigger"
	exit 1
}
grep -q "'v\*'" "$rel" || {
	echo "m8 FAIL: $rel does not trigger on v* tags"
	exit 1
}
grep -q 'GOARCH=amd64' "$rel" || {
	echo "m8 FAIL: $rel does not build linux/amd64"
	exit 1
}
grep -q 'GOOS=linux' "$rel" || {
	echo "m8 FAIL: $rel does not build for linux"
	exit 1
}
grep -q 'qwenban solve' README.md || {
	echo "m8 FAIL: README does not document solve"
	exit 1
}
grep -q 'h` asks for a hint\|hint: push the box' README.md || {
	echo "m8 FAIL: README does not document the hint key"
	exit 1
}
grep -q 'qwenban play' README.md || {
	echo "m8 FAIL: README does not document playing own files"
	exit 1
}
grep -q 'XDG_DATA_HOME/qwenban' README.md || {
	echo "m8 FAIL: README does not say where progress is kept"
	exit 1
}
echo "m8 OK: --version 0.2.0; CHANGELOG has ## 0.2.0; release.yml builds linux/amd64 on v*; README documents solve, hints, files, progress"