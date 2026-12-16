#!/bin/sh
# m2: levels match Boxoban — go test passes with a test diffing all 100
# built-in boards against puzzles 0-99 of 000.txt at the pinned commit.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
if go test -count=1 -v -run 'TestLevelsMatchBoxoban|TestLevelsShape' ./...; then
	echo "m2 OK: all 100 levels match the pinned Boxoban file"
	exit 0
fi
echo "m2 FAIL: level tests failed"
exit 1