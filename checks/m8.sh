#!/bin/sh
# m8 — ACCEPTANCE.md M8: CI, release, README — proven locally, no tag push.
# CI workflow runs build/vet/test/gofmt/headless; the release workflow is a
# v* tag -> linux/amd64 build + GitHub Release with CHANGELOG notes (the
# notes extraction is run here for real); the built binary's version matches
# the CHANGELOG; README covers install, keys, headless, level source;
# LICENSE sits beside the levels.
set -eu
cd "$(dirname "$0")/.."
BIN=$(mktemp -d)/qwenban
go build -o "$BIN" .
TMP=$(mktemp -d)

CI=.github/workflows/ci.yml
REL=.github/workflows/release.yml
for pat in 'go build' 'go vet' 'go test' 'gofmt -l' 'headless'; do
  grep -q -- "$pat" "$CI" || { echo "m8: ci.yml lacks '$pat'" >&2; exit 1; }
done
for pat in 'v\*' 'GOOS=linux GOARCH=amd64' 'CHANGELOG' 'gh release create'; do
  grep -q -- "$pat" "$REL" || { echo "m8: release.yml lacks '$pat'" >&2; exit 1; }
done

# Local release proof: cross-build as the workflow does, version must match
# the CHANGELOG section the workflow would extract.
GOOS=linux GOARCH=amd64 go build -o "$TMP/qwenban-v0.1.0" .
v=$("$TMP/qwenban-v0.1.0" --version)
awk -v ver="## $v" 'index($0, ver) == 1 {p = 1; print; next} /^## /{p = 0} p' \
  CHANGELOG.md > "$TMP/notes.md"
[ -s "$TMP/notes.md" ] || {
  echo "m8: no CHANGELOG section for version $v" >&2; exit 1; }
v2=$("$BIN" --version)
[ "$v2" = "$v" ] || {
  echo "m8: repo build version $v2 differs from cross-built $v" >&2; exit 1; }

test -s README.md || { echo "m8: README.md missing" >&2; exit 1; }
for pat in 'go build' 'headless' 'Boxoban' 'W A S D\|WASD\|arrows'; do
  grep -qi -- "$pat" README.md || { echo "m8: README lacks '$pat'" >&2; exit 1; }
done
test -s levels/LICENSE || { echo "m8: levels/LICENSE missing" >&2; exit 1; }
echo "m8: OK"
