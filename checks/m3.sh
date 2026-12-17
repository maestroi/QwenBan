#!/bin/sh
# M3: every built-in level N equals puzzle N-1 of the pinned Boxoban
# file, row for row (go test against the committed pinned copy).
cd "$(dirname "$0")/.." || exit 1

go test ./internal/levels/ -v -run 'TestMatchesPinnedFile|TestLevelOneKnown|TestEveryLevelWellFormed' || exit 1