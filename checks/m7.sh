#!/bin/sh
# M7: Release and docs. The CI workflow runs go build, go vet, go test,
# empty gofmt -l and headless outcomes on a few levels, and a v* tag would
# build the linux amd64 binary and publish a release with the CHANGELOG
# section as notes (proven locally: workflow exists, local build, --version
# prints the tag's version 0.1.0). README covers install, keys, headless
# mode, level source and licence; the Apache-2.0 LICENSE ships next to the
# levels; the binary is never committed.
set -eu
cd "$(dirname "$0")/.."
export PATH="/usr/local/go/bin:$PATH"

wf=.github/workflows/ci.yml
[ -f "$wf" ] || { echo "m7: missing $wf"; exit 1; }
for step in 'go build' 'go vet ./...' 'go test ./...' 'gofmt -l' '--headless'; do
	grep -q -- "$step" "$wf" || { echo "m7: $wf lacks: $step"; exit 1; }
done
grep -q 'tags/v' "$wf" || { echo "m7: $wf lacks the v* tag trigger"; exit 1; }
grep -Eq 'action-gh-release|gh release|create-release' "$wf" ||
	{ echo "m7: $wf lacks a release publish step"; exit 1; }
grep -q 'CHANGELOG' "$wf" || { echo "m7: $wf does not use the CHANGELOG as notes"; exit 1; }

go build -o qwenban .
[ "$(./qwenban --version)" = "qwenban 0.1.0" ] || { echo "m7: --version does not print 0.1.0"; exit 1; }

for word in 'go build' '--level' '--headless' 'undo' 'restart' 'Boxoban' 'Apache' 'LICENSE'; do
	grep -qi -- "$word" README.md || { echo "m7: README lacks: $word"; exit 1; }
done

[ -f levels.txt ] && [ -f LICENSE.txt ] || { echo "m7: levels.txt/LICENSE.txt missing"; exit 1; }
grep -q 'Apache License' LICENSE.txt || { echo "m7: LICENSE.txt is not Apache-2.0"; exit 1; }
grep -qx '/qwenban' .gitignore || { echo "m7: .gitignore does not list /qwenban"; exit 1; }
if git ls-files --error-unmatch qwenban >/dev/null 2>&1; then
	echo "m7: the binary is committed"; exit 1
fi

echo "m7: OK"
