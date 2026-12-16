#!/bin/sh
# s-m6 — M6: version 0.2.0 ready. main.go says 0.2.0 and a build prints it;
# CHANGELOG has the 0.2.0 section (0.1.0 stays); the release workflow exists
# and checks the tag against main.go; CI gains the solver outcome on puzzles
# of each set; README covers solver, hints, own files and progress; verify.sh
# and the earlier checks m1..m6 all still pass.
set -e
cd "$(dirname "$0")/.."
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
fails=0
need() { # need FILE PATTERN — pattern must appear in FILE
    if ! grep -q -- "$2" "$1"; then
        echo "s-m6: FAIL: $1 does not mention '$2'" >&2
        fails=$((fails + 1))
    fi
}

# main.go says 0.2.0 and a build prints it; a stamped build agrees.
if ! grep -q 'version = "0.2.0"' main.go; then
    echo "s-m6: FAIL: main.go does not say version 0.2.0" >&2
    fails=$((fails + 1))
fi
go build -o "$tmp/q" .
v="$("$tmp/q" --version)"
if [ "$v" != "0.2.0" ]; then
    echo "s-m6: FAIL: plain build prints '$v'; want 0.2.0" >&2
    fails=$((fails + 1))
fi

# CHANGELOG: the 0.2.0 section exists, 0.1.0 stays.
need CHANGELOG.md '## \[0\.2\.0\]'
need CHANGELOG.md '## \[0\.1\.0\]'

# The release workflow checks the tag against main.go's version.
rel=".github/workflows/release.yml"
if [ ! -f "$rel" ]; then
    echo "s-m6: FAIL: $rel missing" >&2
    fails=$((fails + 1))
else
    need "$rel" "main.go"
    need "$rel" "v\\*"
fi

# CI on push and PR, plus the solver outcome on puzzles of each set.
ci=".github/workflows/ci.yml"
if [ ! -f "$ci" ]; then
    echo "s-m6: FAIL: $ci missing" >&2
    fails=$((fails + 1))
else
    need "$ci" "push:"
    need "$ci" "pull_request:"
    need "$ci" "solve"
    need "$ci" "unfiltered"
    need "$ci" "hard"
fi

# README covers the solver, hints, playing own files and progress.
need README.md "solve"
need README.md "hint"
need README.md "play"
need README.md "progress"

# Nothing existing breaks: verify.sh and the earlier checks all pass.
for c in m1 m2 m3 m4 m5 m6; do
    if ! sh "checks/$c.sh" > "$tmp/$c.log" 2>&1; then
        echo "s-m6: FAIL: checks/$c.sh failed:" >&2
        tail -5 "$tmp/$c.log" >&2
        fails=$((fails + 1))
    fi
done
if ! ./verify.sh > "$tmp/verify.log" 2>&1; then
    echo "s-m6: FAIL: verify.sh failed:" >&2
    tail -5 "$tmp/verify.log" >&2
    fails=$((fails + 1))
fi

if [ "$fails" != 0 ]; then
    exit 1
fi
echo "s-m6: OK"