#!/bin/sh
# M8: version is 0.2.0; CI runs on push and pull request and
# includes solver outcomes on a few puzzles of each set (run
# locally here); the release workflow builds linux/amd64 from a
# v* tag, uses the matching CHANGELOG section, and fails when
# the tag mismatches main.go; README documents the solver,
# hints, playing own files and where progress is kept; go.mod
# is Go 1.27 with only x/term; no binary is committed.
set -u
cd "$(dirname "$0")/.."
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT INT TERM
go build -o "$tmp/qwenban" . || exit 1
[ "$("$tmp/qwenban" --version)" = "qwenban 0.2.0" ] || { echo "v2-m8: --version is not qwenban 0.2.0"; exit 1; }
grep -q '^var version = "0.2.0"' main.go || { echo "v2-m8: main.go version is not 0.2.0"; exit 1; }
if git ls-files | grep -qx 'qwenban'; then echo "v2-m8: binary committed"; exit 1; fi
grep -q '^go 1.27$' go.mod || { echo "v2-m8: go.mod is not go 1.27"; exit 1; }
deps=$(grep -c 'require' go.mod)
grep -q 'golang.org/x/term' go.mod || { echo "v2-m8: x/term missing from go.mod"; exit 1; }
[ "$deps" -le 2 ] || { echo "v2-m8: unexpected extra dependencies in go.mod"; cat go.mod; exit 1; }
grep -q '## \[0.2.0\]' CHANGELOG.md || { echo "v2-m8: CHANGELOG has no 0.2.0 section"; exit 1; }
for needle in 'solve' 'hint' 'qwenban play' 'XDG_DATA_HOME' 'progress' '--headless' 'WASD' 'Boxoban'; do
    grep -qi -- "$needle" README.md || { echo "v2-m8: README missing $needle"; exit 1; }
done
grep -q 'pull_request' .github/workflows/ci.yml || { echo "v2-m8: CI not on pull_request"; exit 1; }
grep -q '"solve"' .github/workflows/ci.yml || { echo "v2-m8: CI has no solver outcome"; exit 1; }
grep -q 'unfiltered/test/000.txt' .github/workflows/ci.yml || { echo "v2-m8: CI solver does not use unfiltered"; exit 1; }
grep -q 'hard/000.txt' .github/workflows/ci.yml || { echo "v2-m8: CI solver does not use hard"; exit 1; }
grep -q '"v\*"' .github/workflows/release.yml || { echo "v2-m8: release not on v* tags"; exit 1; }
grep -q 'GOARCH: amd64' .github/workflows/release.yml || { echo "v2-m8: release not linux/amd64"; exit 1; }
# Tag guard, as in release.yml: v0.2.0 matches, v0.1.0 does not.
for tag in v0.2.0 v0.1.0; do
    GITHUB_REF_NAME="$tag" python3 - <<'PY' >"$tmp/guard.out" 2>&1 && guard=0 || guard=$?
import os, pathlib, re, sys
tag = os.environ["GITHUB_REF_NAME"]
m = re.search(r'^var version = "([^"]+)"', pathlib.Path("main.go").read_text(), re.M)
if not m or tag != "v" + m.group(1):
    sys.exit(f"release: tag {tag} does not match version {m.group(1) if m else '?'} in main.go")
print(f"release: tag {tag} matches version {m.group(1)} in main.go")
PY
    if [ "$tag" = "v0.2.0" ]; then
        [ "$guard" = 0 ] || { echo "v2-m8: tag guard rejects v0.2.0: $(cat "$tmp/guard.out")"; exit 1; }
    else
        [ "$guard" != 0 ] || { echo "v2-m8: tag guard accepts mismatched $tag"; exit 1; }
    fi
done
# CHANGELOG extraction, as in release.yml: v0.2.0 yields notes.
GITHUB_REF_NAME=v0.2.0 python3 - <<'PY' || { echo "v2-m8: CHANGELOG extraction for v0.2.0 failed"; exit 1; }
import pathlib, sys
text = pathlib.Path("CHANGELOG.md").read_text()
marker = "## [0.2.0]"
if marker not in text:
    sys.exit("no CHANGELOG section")
rest = text[text.index(marker):]
end = rest.find("\n## [", 1)
notes = (rest if end == -1 else rest[:end]).split("\n", 1)[1].strip()
if not notes:
    sys.exit("empty CHANGELOG section")
print("CHANGELOG extraction OK")
PY
# Run the CI solver outcome locally: first three of each set.
base=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409
curl -fsSL -o "$tmp/unfiltered.txt" "$base/unfiltered/test/000.txt" \
    || { echo "v2-m8: cannot download unfiltered file"; exit 1; }
curl -fsSL -o "$tmp/hard.txt" "$base/hard/000.txt" \
    || { echo "v2-m8: cannot download hard file"; exit 1; }
QB="$tmp/qwenban" TMP="$tmp" python3 - <<'PY' || { echo "v2-m8: CI solver outcome failed locally"; exit 1; }
import os, re, subprocess, sys
for label, path in [("unfiltered", f"{os.environ['TMP']}/unfiltered.txt"),
                    ("hard", f"{os.environ['TMP']}/hard.txt")]:
    sections = re.split(r'^; (\d+)\s*$', open(path).read(), flags=re.M)
    for n in range(3):
        rows = [l for l in sections[2 + 2*n].strip("\n").splitlines() if l]
        f = f"{os.environ['TMP']}/{label}-{n}.xsb"
        open(f, "w").write("\n".join(rows) + "\n")
        r = subprocess.run([os.environ["QB"], "solve", f], capture_output=True, text=True, timeout=10)
        if r.returncode != 0 or not re.fullmatch(r'[lurdLURD]+\n?', r.stdout):
            sys.exit(f"{label} puzzle {n}: exit {r.returncode} out={r.stdout!r} err={r.stderr!r}")
        print(f"{label} puzzle {n}: solved ({len(r.stdout.strip())} moves)")
print("CI solver outcome OK")
PY
echo "v2-m8: OK"
