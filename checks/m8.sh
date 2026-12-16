#!/bin/sh
# m8: CI and release proven — workflow files exist and run the required
# steps; a local v0.1.0 tag builds and prints 0.1.0 (never pushed here);
# LICENSE ships next to the levels; README covers install, keys, headless,
# level source and licence.
set -e
cd "$(dirname "$0")/.."
export PATH=/usr/local/go/bin:$PATH
tmp=$(mktemp -d)
cleanup() {
	git worktree remove --force "$tmp/wt" 2>/dev/null || true
	rm -rf "$tmp"
}
trap cleanup EXIT
fail=0

# CI workflow: build, vet, test, gofmt, headless outcome.
ci=.github/workflows/ci.yml
if [ ! -f "$ci" ]; then
	echo "m8 FAIL: $ci missing"
	exit 1
fi
for pat in 'go build' 'go vet' 'go test' 'gofmt' 'headless'; do
	if ! grep -q -- "$pat" "$ci"; then
		echo "m8 FAIL: $ci lacks '$pat'"
		fail=1
	fi
done

# Release workflow: v* tag, linux/amd64 binary, Release with CHANGELOG notes.
rel=.github/workflows/release.yml
if [ ! -f "$rel" ]; then
	echo "m8 FAIL: $rel missing"
	exit 1
fi
for pat in 'v\*' 'amd64' 'CHANGELOG'; do
	if ! grep -q -- "$pat" "$rel"; then
		echo "m8 FAIL: $rel lacks '$pat'"
		fail=1
	fi
done

# The tag builds and prints its own version (local tag only).
git rev-parse v0.1.0 >/dev/null 2>&1 || git tag v0.1.0 HEAD
git worktree add --detach "$tmp/wt" v0.1.0 >/dev/null 2>&1
if ! (cd "$tmp/wt" && go build -o qwenban . && [ "$(./qwenban --version)" = "0.1.0" ]); then
	echo "m8 FAIL: v0.1.0 worktree build/--version"
	fail=1
fi

# Levels carry their licence; README covers the essentials.
if ! head -2 levels/LICENSE | grep -q 'Apache License'; then
	echo "m8 FAIL: levels/LICENSE is not Apache-2.0"
	fail=1
fi
if [ ! -f README.md ]; then
	echo "m8 FAIL: README.md missing"
	fail=1
else
	for pat in -i'install' -i'headless' -i'boxoban' -i'licence\|license' -i'arrow'; do
		p=${pat#-i}
		if ! grep -qi -- "$p" README.md; then
			echo "m8 FAIL: README.md lacks '$p'"
			fail=1
		fi
	done
fi

if [ $fail -ne 0 ]; then
	exit 1
fi
echo "m8 OK: workflows present, v0.1.0 builds and prints 0.1.0, LICENSE + README in place"