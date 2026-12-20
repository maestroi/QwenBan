#!/bin/sh
# g2-M8: release 0.2.0 ready (no merge or tag needed) — README documents the
# solver, the hint key, playing own level files and where progress is kept;
# CHANGELOG has the 0.2.0 section; ci.yml runs the solver on both sets;
# release.yml exists; the local build's --version prints the manifest version.
cd "$(dirname "$0")/.." || exit 1

go build -o qwenban . || { echo "g2m8: build failed"; exit 1; }

VER=$(sed -n 's/^var version = "\(.*\)"$/\1/p' main.go)
[ "$VER" = "0.2.0" ] || { echo "g2m8: manifest version $VER, want 0.2.0"; exit 1; }
./qwenban --version | grep -q "0\.2\.0" || { echo "g2m8: --version does not print 0.2.0"; exit 1; }

# README: solver, hint, own files, progress location
grep -q 'qwenban solve' README.md || { echo "g2m8: README lacks solve docs"; exit 1; }
grep -q 'no solution' README.md || { echo "g2m8: README lacks no solution"; exit 1; }
grep -q ' hint' README.md || grep -q '`h`' README.md || { echo "g2m8: README lacks hint docs"; exit 1; }
grep -q 'qwenban play' README.md || { echo "g2m8: README lacks play docs"; exit 1; }
grep -q 'XDG_DATA_HOME' README.md || { echo "g2m8: README lacks progress location"; exit 1; }

# CHANGELOG: this goal's section
awk '/^## 0\.2\.0$/{f=1;next} f&&/^## /{exit} f' CHANGELOG.md | grep -q 'solve' \
	|| { echo "g2m8: CHANGELOG 0.2.0 section lacks the solver"; exit 1; }

# CI runs the solver on a puzzle of each set; release workflow exists
grep -q 'Solver' .github/workflows/ci.yml || { echo "g2m8: ci.yml lacks the solver step"; exit 1; }
grep -q "tags: \['v\*'\]" .github/workflows/release.yml || { echo "g2m8: release.yml lacks v* trigger"; exit 1; }

echo "g2m8: OK"