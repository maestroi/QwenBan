#!/bin/sh
# m7.sh — ACCEPTANCE.md M7: shipped as release.
# Judged from what a person can see today: `--version` prints the goal's
# version 0.1.0; CI (ci.yml) runs gofmt, vet, build, test and the headless
# checks on push/PR; release.yml builds the linux amd64 binary on a v* tag,
# stamps the tag into --version and publishes a GitHub Release with the
# CHANGELOG section as notes; README covers install, keys, headless, the
# Boxoban source and its licence; the Boxoban LICENSE ships next to the
# levels; and the shipped state exists: the v0.1.0 tag on origin (judged by
# ls-remote, the only place a pushed tag lives — a local tag alone means
# nothing was pushed) AND the GitHub Release for it published carrying the
# linux/amd64 binary asset and the CHANGELOG notes (judged from the Release
# API JSON). A person does both; until then this check fails
# honestly on the missing tag alone. QWENBAN_REL_URL overrides the Release
# API URL (tests judge that branch against a fake API, no network).
set -e
here=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
cd "$here"
go build -o "$tmp/qwenban" .
fails=0
need() { # file pattern what
	grep -qE "$2" "$1" || { echo "m7: FAIL $3 ($1 lacks '$2')"; fails=$((fails + 1)); }
}

out=$("$tmp/qwenban" --version 2>&1) || true
[ "$out" = "qwenban 0.1.0" ] || { echo "m7: FAIL --version prints '$out', want 'qwenban 0.1.0'"; fails=$((fails + 1)); }

ci=.github/workflows/ci.yml
need "$ci" "on:" "CI triggers"
need "$ci" "push:" "CI runs on push"
need "$ci" "pull_request:" "CI runs on PR"
need "$ci" "gofmt" "CI runs gofmt"
need "$ci" "go vet" "CI runs vet"
need "$ci" "go build" "CI runs build"
need "$ci" "go test" "CI runs test"
need "$ci" "headless_check" "CI runs the headless checks"

rel=.github/workflows/release.yml
need "$rel" "tags:" "release triggers on tags"
need "$rel" "'v\*'" "release triggers on v* tags"
need "$rel" "linux/amd64" "release builds linux/amd64"
need "$rel" "X main.version" "release stamps the version"
need "$rel" "CHANGELOG" "release notes come from the CHANGELOG"
need "$rel" "gh release create" "release publishes a GitHub Release"

readme=README.md
need "$readme" "go install|go build -o qwenban" "README covers install"
need "$readme" "arrows|WASD" "README covers the keys"
need "$readme" "[Hh]eadless" "README covers headless mode"
need "$readme" "[Bb]oxoban" "README names the level source"
need "$readme" "Apache" "README names the licence"

test -s levels/LICENSE || { echo "m7: FAIL levels/LICENSE missing"; fails=$((fails + 1)); }

if git ls-remote --tags origin refs/tags/v0.1.0 2>/dev/null | grep -q "refs/tags/v0.1.0"; then
	# Tag pushed: shipped means the GitHub Release for it exists too. The
	# REST API answers 200 only when a Release with that tag name exists.
	url=$(git remote get-url origin 2>/dev/null || true)
	case $url in
	git@github.com:*) repo=${url#git@github.com:} ;;
	https://github.com/*) repo=${url#https://github.com/} ;;
	*) repo="" ;;
	esac
	repo=${repo%.git}
	relurl=${QWENBAN_REL_URL:-}
	[ -n "$relurl" ] || [ -z "$repo" ] || relurl="https://api.github.com/repos/$repo/releases/tags/v0.1.0"
	if [ -n "$relurl" ]; then
		reljson=$(curl -sf "$relurl") || reljson=""
		if [ -z "$reljson" ]; then
			echo "m7: FAIL tag v0.1.0 pushed but no GitHub Release v0.1.0 is published (release.yml did not run or failed)"
			fails=$((fails + 1))
		else
			# Shipped also means: the Release carries the linux/amd64 binary
			# (the qwenban asset release.yml uploads) and its notes are the
			# CHANGELOG '## 0.1.0' section — both judged from the API JSON.
			echo "$reljson" | grep -qE '"name":[[:space:]]*"qwenban"' || {
				echo "m7: FAIL Release v0.1.0 carries no qwenban binary asset (the linux/amd64 build release.yml uploads)"
				fails=$((fails + 1))
			}
			note=$(awk -v h="## 0.1.0" 'index($0, h) == 1 { found = 1; next } /^## / { found = 0 } found' CHANGELOG.md | grep -m1 -v '^[[:space:]]*$')
			if [ -n "$note" ] && ! printf '%s' "$reljson" | grep -qF "$note"; then
				echo "m7: FAIL Release v0.1.0 notes do not carry the CHANGELOG '## 0.1.0' section"
				fails=$((fails + 1))
			fi
		fi
	fi
else
	echo "m7: FAIL tag v0.1.0 not pushed — no GitHub Release exists yet (a person pushes the tag)"
	fails=$((fails + 1))
fi

[ "$fails" -eq 0 ] || { echo "m7: FAIL $fails check(s) failed"; exit 1; }
echo "m7: OK — version 0.1.0, CI and release workflows complete, README complete, licence shipped, tag and Release (binary + notes) present"