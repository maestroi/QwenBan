#!/bin/sh
# m6 — M6: CI, release and docs. The CI workflow runs on push and PR and
# its steps include go build, go vet, go test, gofmt and headless checks;
# a release workflow builds linux amd64 on v* tags and publishes with the
# CHANGELOG section; a local build stamped 0.1.0 prints 0.1.0; README and
# LICENSE cover install, keys, headless, level source and licence; no
# binary is committed.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fails=0
need() { # need FILE PATTERN — pattern must appear in FILE
    if ! grep -q -- "$2" "$1"; then
        echo "m6: FAIL: $1 does not mention '$2'" >&2
        fails=$((fails + 1))
    fi
}

# CI workflow: push and PR triggers, the required commands, headless checks.
ci=".github/workflows/ci.yml"
if [ ! -f "$ci" ]; then
    echo "m6: FAIL: $ci missing" >&2
    fails=$((fails + 1))
else
    need "$ci" "push:"
    need "$ci" "pull_request:"
    need "$ci" "go build"
    need "$ci" "go vet"
    need "$ci" "go test ./..."
    need "$ci" "gofmt -l"
    need "$ci" "headless"
fi

# Release workflow: v* tags, linux amd64, published with CHANGELOG notes.
rel=".github/workflows/release.yml"
if [ ! -f "$rel" ]; then
    echo "m6: FAIL: $rel missing" >&2
    fails=$((fails + 1))
else
    need "$rel" "v\\*"
    need "$rel" "linux"
    need "$rel" "amd64"
    need "$rel" "release"
    need "$rel" "CHANGELOG"
fi

# A local build stamped with the current version prints it; the default
# build ends at the version in main.go (0.2.0 since the solver goal).
go build -ldflags "-X main.version=0.1.0" -o "$tmp/q" .
v="$("$tmp/q" --version)"
if [ "$v" != "0.1.0" ]; then
    echo "m6: FAIL: stamped build prints '$v'; want 0.1.0" >&2
    fails=$((fails + 1))
fi
go build -o "$tmp/q2" .
v="$("$tmp/q2" --version)"
if [ "$v" != "0.2.0" ]; then
    echo "m6: FAIL: plain build prints '$v'; want 0.2.0" >&2
    fails=$((fails + 1))
fi

# README covers install, keys, headless mode, level source and licence.
if [ ! -f README.md ]; then
    echo "m6: FAIL: README.md missing" >&2
    fails=$((fails + 1))
else
    need README.md "go build -o qwenban ."
    need README.md "arrows/WASD"
    need README.md "headless"
    need README.md "Boxoban"
    need README.md "Apache-2.0"
fi

# The Apache-2.0 LICENSE ships next to the levels; CHANGELOG has 0.1.0.
if ! grep -q "Apache License" internal/levels/LICENSE; then
    echo "m6: FAIL: internal/levels/LICENSE is not the Apache license" >&2
    fails=$((fails + 1))
fi
if ! grep -q '## \[0\.1\.0\]' CHANGELOG.md; then
    echo "m6: FAIL: CHANGELOG.md has no 0.1.0 section" >&2
    fails=$((fails + 1))
fi

# No binary committed.
if git ls-files | grep -qx 'qwenban'; then
    echo "m6: FAIL: qwenban binary is committed" >&2
    fails=$((fails + 1))
fi

if [ "$fails" != 0 ]; then
    exit 1
fi
echo "m6: OK"