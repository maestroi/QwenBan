#!/bin/sh
# release_check.sh — dry-run the release workflow's mechanism against a
# synthetic tag derived from main.go's manifest version, so drift in the
# tag-stamping or CHANGELOG-notes path is caught on CI today, before a
# person pushes the real v* tag (pushing a tag is never the loop's job).
# Mirrors .github/workflows/release.yml step for step. Exit 0 = pass.
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
cd "$here"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

manifest=$(sed -n 's/^var version = "\([^"]*\)"$/\1/p' main.go)
[ -n "$manifest" ] || { echo "release_check: FAIL no 'var version' in main.go"; exit 1; }

# release.yml: Tag matches the manifest version (here: the tag is derived
# from the manifest, so the guard trivially holds; the point is the sed).
version="$manifest"

# release.yml: Build linux/amd64 binary — stamp the tag into --version.
GOOS=linux GOARCH=amd64 go build -ldflags "-X main.version=$version" -o "$tmp/qwenban" .
got=$("$tmp/qwenban" --version 2>&1) || true
[ "$got" = "qwenban $version" ] || { echo "release_check: FAIL --version printed '$got', want 'qwenban $version'"; exit 1; }

# release.yml: Release notes from the CHANGELOG section.
awk -v h="## $version" 'index($0, h) == 1 { found = 1; next } /^## / { found = 0 } found' CHANGELOG.md > "$tmp/release-notes.md"
[ -s "$tmp/release-notes.md" ] || { echo "release_check: FAIL CHANGELOG.md has no '## $version' section"; exit 1; }

# release.yml: Publish GitHub Release — the workflow must still do the
# stamping and publishing this dry-run just proved.
grep -q "X main.version" .github/workflows/release.yml || { echo "release_check: FAIL release.yml does not stamp main.version"; exit 1; }
grep -q "gh release create" .github/workflows/release.yml || { echo "release_check: FAIL release.yml does not publish a release"; exit 1; }

echo "release_check: OK — tag v$manifest would stamp 'qwenban $manifest' and release the CHANGELOG '## $manifest' notes"
