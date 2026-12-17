#!/bin/sh
# M7: CI, release and docs: workflow files exist and cover build/vet/
# test/gofmt/headless, a v* release workflow exists, the binary is not
# committed, gofmt is clean, verify.sh passes, --version prints the
# goal's version (0.1.0 then, 0.2.0 since the solver goal), README
# covers install/keys/headless/source/licence, an Apache-2.0 LICENSE
# sits next to the levels.
cd "$(dirname "$0")/.." || exit 1
status=0

ls .github/workflows/*.yml README.md LICENSE* >/dev/null 2>&1 ||
	{ echo "m7: missing workflow/README/LICENSE files"; status=1; }
ls internal/levels/boxoban.txt internal/levels/LICENSE >/dev/null 2>&1 ||
	{ echo "m7: levels or their LICENSE missing"; status=1; }

if git ls-files | grep -x qwenban >/dev/null; then
	echo "m7: the binary is committed"
	status=1
fi

out=$(gofmt -l .)
[ -z "$out" ] || { echo "m7: gofmt lists: $out"; status=1; }

./verify.sh | grep -q '^verify: OK$' || { echo "m7: verify.sh did not print verify: OK"; status=1; }

go build -o qwenban . || exit 1
v=$(./qwenban --version)
rm -f qwenban
[ "$v" = "qwenban 0.2.0" ] || { echo "m7: version is $v, want qwenban 0.2.0"; status=1; }

grep -q 'go build' .github/workflows/*.yml || { echo "m7: workflow missing go build"; status=1; }
grep -q 'go vet' .github/workflows/*.yml || { echo "m7: workflow missing go vet"; status=1; }
grep -q 'go test' .github/workflows/*.yml || { echo "m7: workflow missing go test"; status=1; }
grep -q 'gofmt' .github/workflows/*.yml || { echo "m7: workflow missing gofmt"; status=1; }
grep -rq 'headless' .github/workflows/ || { echo "m7: workflow missing headless outcome"; status=1; }
grep -q 'tags:' .github/workflows/release.yml 2>/dev/null ||
	{ echo "m7: no release workflow triggered on tags"; status=1; }

grep -qi 'install' README.md || { echo "m7: README missing install"; status=1; }
grep -qi 'headless' README.md || { echo "m7: README missing headless mode"; status=1; }
grep -qi 'boxoban' README.md || { echo "m7: README missing level source"; status=1; }
grep -qi 'apache' README.md || { echo "m7: README missing licence"; status=1; }

exit $status