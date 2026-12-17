#!/bin/sh
# s8 (M8): docs, version, release ready: README documents the solver,
# hints, own level files and the progress location; CHANGELOG has a
# 0.2.0 section; --version prints qwenban 0.2.0; the CI and release
# workflows exist and CI covers the solver outcome.
cd "$(dirname "$0")/.." || exit 1
status=0

go build -o qwenban . || exit 1
v=$(./qwenban --version)
rm -f qwenban
[ "$v" = "qwenban 0.2.0" ] || { echo "s8: version is $v, want qwenban 0.2.0"; status=1; }

grep -qi 'solver\|solve' README.md || { echo "s8: README missing the solver"; status=1; }
grep -qi 'hint' README.md || { echo "s8: README missing hints"; status=1; }
grep -qi 'play .*file\|level file\|\.xsb' README.md || { echo "s8: README missing own level files"; status=1; }
grep -qi 'XDG_DATA_HOME\|\.local/share' README.md || { echo "s8: README missing the progress location"; status=1; }

grep -q '0\.2\.0' CHANGELOG.md || { echo "s8: CHANGELOG missing a 0.2.0 section"; status=1; }

test -f .github/workflows/ci.yml || { echo "s8: ci.yml missing"; status=1; }
test -f .github/workflows/release.yml || { echo "s8: release.yml missing"; status=1; }
grep -q 'solve' .github/workflows/ci.yml || { echo "s8: CI missing the solver outcome"; status=1; }

exit $status