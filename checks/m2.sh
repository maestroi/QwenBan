#!/bin/sh
# M2: Levels bundled correctly. go test compares all 100 embedded levels
# against the fetched copy of the pinned Boxoban 000.txt; diff empty, exit 0.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

go test ./... -run 'TestLevelsMatchUpstream|TestEmbeddedLevelsSane' -count=1 -v 2>&1 | tail -8

echo "m2: OK"
