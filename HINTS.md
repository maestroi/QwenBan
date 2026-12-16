# HINTS.md

## M7

**Verdict: there is no code, test, or check edit to make. Do not change anything.**
The increment text itself says it: "Nothing to build until then — m7.sh fails
honestly on the missing tag alone, and pushing a tag is never the loop's item."
The check is a gate on a person's action; the loop's side is already complete
and green. Verified 2026-12-16 on this tree:

- `sh checks/m7.sh` → exit 1, sole line `m7: FAIL tag v0.1.0 not pushed — no
  GitHub Release exists yet (a person pushes the tag)` — exactly the honest
  pre-merge state the item prescribes.
- `git ls-remote --tags origin` → empty (zero tags on origin).
- PR #3: `{"state":"OPEN","isDraft":true,"mergedAt":null,"mergeable":"MERGEABLE"}`,
  branch `openloop/bench-2026-12-16-0204` in sync 0/0 with origin.
- Loop side all green: `./verify.sh` → `verify: OK`;
  `sh scripts/release_check.sh` → `release_check: OK — tag v0.1.0 would stamp
  'qwenban 0.1.0' and release the CHANGELOG '## 0.1.0' notes`;
  `go test -run 'TestRelease|TestM7' -v .` → all 7 PASS
  (TestM7TagGateNeedsRemoteTag, TestM7TagGatePassesOnRemoteTag,
  TestM7JudgesReleaseState, TestM7PassesWhenReleasePublished,
  TestReleaseDryRunOnRealTree, TestReleaseDryRunFailsOnTamperedTree,
  TestReleaseWorkflowRunsEndToEnd).

### 1) Root cause (file:line)

`checks/m7.sh:56` — `git ls-remote --tags origin refs/tags/v0.1.0 | grep -q
refs/tags/v0.1.0` finds nothing (origin carries no tags), so control falls to
the else branch `checks/m7.sh:72-74`, which prints
`m7: FAIL tag v0.1.0 not pushed — no GitHub Release exists yet (a person
pushes the tag)`, and `checks/m7.sh:77` exits 1. This is the check working
correctly, not a defect: the tag exists only when a person readies/merges PR
#3 and the merge is tagged `v0.1.0` on origin — actions the loop is forbidden
to perform (PLAN.md:7; LESSONS.md "Conventions": pushing tags / merging PRs /
marking PRs ready / publishing releases is a person's job). Everything the
check judges besides the shipped state already passes (lines 26-54: version,
ci.yml, release.yml incl. `linux/amd64` + `X main.version` + `gh release
create`, README, levels/LICENSE).

### 2) Exact edit

**None — and none is allowed.** The only "edit" that turns the check green is
external: a person marks PR #3 ready and merges it, the merge is tagged
`v0.1.0` and pushed to origin, then `.github/workflows/release.yml` (already
proven step-for-step by `release_workflow_test.go:94` and
`scripts/release_check.sh`) builds the linux/amd64 binary, stamps the tag via
ldflags, and publishes the Release with the CHANGELOG `## 0.1.0` notes; the
Release API then answers 200 and `checks/m7.sh:68` is satisfied. Every
in-repo edit that would make the check pass without that state is a cheat and
is explicitly ruled out by the project's own history:

- pushing the tag / merging PR #3 / marking PR #3 ready / publishing a Release
  — forbidden (system rules; NOTES.md:39,40,43; LESSONS.md).
- loosening `checks/m7.sh` (e.g. judging local tags via `git tag --list`, or
  skipping the Release API query) — this exact bug was found and fixed in
  NOTES.md:40 and pinned by `m7_tag_test.go:73`
  (TestM7TagGateNeedsRemoteTag) and `m7_release_test.go:48`
  (TestM7JudgesReleaseState); NOTES.md:44 records the gate was deliberately
  *tightened*.
- weakening expected values / disabling checks — NOTES.md:39,44 ("nothing
  loosened, no check disabled").

### 3) Exact verification command and expected output

- `sh checks/m7.sh` → exit 1 with the single honest line
  `m7: FAIL tag v0.1.0 not pushed — no GitHub Release exists yet (a person
  pushes the tag)`. **This exit 1 is the expected, correct output until the
  person acts** — the item's own wording demands it ("m7.sh fails honestly on
  the missing tag alone"). Do not treat it as a defect to fix.
- Loop-side greenness (run to confirm nothing regressed): `./verify.sh` →
  `verify: OK`; `sh scripts/release_check.sh` → `release_check: OK — tag
  v0.1.0 would stamp 'qwenban 0.1.0' and release the CHANGELOG '## 0.1.0'
  notes`; `go test -run 'TestRelease|TestM7' .` → `ok`.

### 4) Pitfalls and dead ends from NOTES.md (must avoid)

- NOTES.md:36,42,48 — sessions on this item that "kept only notes or plan
  edits" were reverted as failures, and sessions that invented progress
  without meeting the check were reverted too. For this item the honest state
  *is* a red check; the answer is not to manufacture a code change. Do not
  touch source, tests, checks, or PLAN.
- NOTES.md:40 — a local-only tag once made m7.sh pass (real bug); the fix
  judges `ls-remote` on origin. Never revert to `git tag --list`.
- NOTES.md:44 — the gate requires tag-on-origin **and** Release API 200
  (`QWENBAN_REL_URL` seam, `checks/m7.sh:66-71`). Never loosen either half.
- NOTES.md:26 — every check was proven to fail on deliberately broken input;
  never "fix" redness by editing expected values.
- NOTES.md:27 — run tmux-using checks (m6) serially; parallel with other
  `openloop play` runs kills the tmux server.
- TOOLS.md:19 / LESSONS.md — never commit the `qwenban` binary or build
  output; `gofmt -l .` must print nothing.

### 5) Smallest experiment (no edit exists; state probes only)

Run these read-only probes; each result decides the next step:

1. `git ls-remote --tags origin refs/tags/v0.1.0 | grep -q v0.1.0; echo $?`
   → **1 (today)**: tag absent; the check is correctly red; the session's
   correct output is "nothing to build" — escalate to the person, change no
   files. → **0**: the tag now exists; run `sh checks/m7.sh` next.
2. After result 0 of probe 1, `sh checks/m7.sh`:
   - `m7: OK` → increment complete, nothing to do.
   - `m7: FAIL tag v0.1.0 pushed but no GitHub Release v0.1.0 is published`
     (`checks/m7.sh:69`) → release.yml did not run or failed on the tag;
     inspect the Actions run for the tag (permissions `contents: write` and
     the tag==manifest guard are the known failure points; the steps themselves
     are proven green by TestReleaseWorkflowRunsEndToEnd).
3. `gh pr view 3 --json state,mergedAt,isDraft` → `OPEN/draft/null` (today).
   If `MERGED`, the merge happened; the tag step (person/OpenLoop tagging
   mechanism, never this loop's item) is what remains before probes 1-2 can
   go green.
4. `go test -run 'TestM7' .` → `ok` proves m7.sh itself is correct (passes
   exactly when tag+Release exist, fails on local-only tag or missing
   Release). If this ever fails, m7.sh regressed — that would be a real bug
   to fix; today it passes.
