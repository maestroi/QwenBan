#!/bin/sh
# M8 — the goal ships as 0.2.0, proven locally only (PLAN ruling: a person
# merges and OpenLoop tags the merge; nothing here tags, pushes or publishes).
# Runs the workflows' own steps: both YAML files parse; ci.yml runs ./verify.sh
# and its "solver outcome" step (solve the first two puzzles of each vendored
# Boxoban set and replay each solution) passes in a fresh clone; release.yml's
# tag-vs-VERSION step passes for the real tag and rejects a wrong one; its
# CHANGELOG-notes extraction prints the top section; a fresh clone builds and
# the stamped build prints the manifest version; VERSION and the CHANGELOG's
# top section agree; no binary is committed.
set -e
cd "$(dirname "$0")/.."

fail() { echo "FAIL: $1"; exit 1; }

v=$(cat VERSION)
[ "$v" = "0.2.0" ] || fail "VERSION is '$v', want 0.2.0"

d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT

# 1. Both workflows parse as YAML.
python3 -c "import yaml; [yaml.safe_load(open(f)) for f in ['.github/workflows/ci.yml', '.github/workflows/release.yml']]" \
  || fail "a workflow does not parse as YAML"

# 2. ci.yml runs the repo gate.
grep -q 'verify\.sh' .github/workflows/ci.yml || fail "ci.yml does not run verify.sh"

# 3. VERSION and the CHANGELOG's top section agree.
top=$(grep -m1 '^## ' CHANGELOG.md)
[ "$top" = "## $v" ] || fail "CHANGELOG top section is '$top', want '## $v'"

# 4. No binary is committed.
if git ls-files | grep -qx qwenban; then fail "the qwenban binary is committed"; fi
if git ls-files | grep -qE '\.(tar\.gz|tgz|zip|exe|so|dll|dylib)$'; then fail "a binary artifact is committed"; fi

# 5. Fresh clone builds; the stamped build prints the manifest version.
git clone -q . "$d/c"
cd "$d/c"
go build -ldflags "-X main.version=$v" -o q .
out=$(./q --version)
[ "$out" = "$v" ] || fail "stamped --version printed '$out', want $v"

# extract WORKFLOW STEP-NAME: prints that step's run: block, dedented, so the
# workflow's own commands run here unmodified.
extract() {
  awk -v name="$2" '
    $0 == "      - name: " name { f = 1; next }
    f && /^      - / { exit }
    f && $0 == "        run: |" { r = 1; next }
    r { sub(/^          /, ""); print }
  ' "$1"
}

# 6. release.yml's tag-vs-VERSION step, run locally: real tag passes, wrong
# tag is rejected with exit 1.
extract .github/workflows/release.yml "Tag matches VERSION" > "$d/tagcheck.sh"
( cd "$d/c" && GITHUB_REF_NAME="v$v" sh "$d/tagcheck.sh" >/dev/null ) \
  || fail "release.yml tag check rejects the real tag v$v"
rc=0
( cd "$d/c" && GITHUB_REF_NAME="v9.9.9" sh "$d/tagcheck.sh" >/dev/null 2>&1 ) || rc=$?
[ "$rc" -eq 1 ] || fail "release.yml tag check accepted wrong tag v9.9.9 (rc=$rc)"

# 7. release.yml's CHANGELOG-notes extraction prints the 0.2.0 section body.
extract .github/workflows/release.yml "Release notes from CHANGELOG" > "$d/notes.sh"
( cd "$d/c" && GITHUB_REF_NAME="v$v" sh "$d/notes.sh" > "$d/notes.out" )
grep -q 'solver release' "$d/notes.out" || { cat "$d/notes.out"; fail "notes extraction missed the 0.2.0 section"; }
if grep -q '^## ' "$d/notes.out"; then fail "notes contain a section header"; fi

# 8. ci.yml's solver outcome in the fresh clone: every vendored set's first
# two puzzles solve and replay to solved.
extract .github/workflows/ci.yml "solver outcome" > "$d/solver.sh"
( cd "$d/c" && sh "$d/solver.sh" > "$d/solver.out" 2>&1 ) \
  || { cat "$d/solver.out"; fail "ci.yml solver outcome failed"; }

echo "m8: OK"