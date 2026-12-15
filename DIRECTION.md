# DIRECTION — qwenban

**Focus:** The project is complete: verify.sh + m1–m9 all run once on 2026-12-15 against a fresh HEAD build and all passed (`verify: OK`, `M1 OK`…`M9 OK`); DONE holds the evidence. The only remaining GOAL act is the human v0.1.0 tag/merge push (release.yml + CHANGELOG ready for it) — no new plan work.

**Parked:** Nothing to start. Do not add `--help` (three testers ruled it a non-defect; needs a GOAL change). Never weaken/skip CI steps or edit loop-owned files (PLAN item text, TOOLS.md's openloop block, GOAL/HINTS).

**Watch:** No failure pattern — 10/10 checks green, no unchecked or blocked items. The sessions' repeated `openloop play`/`./qwenban`/`qb` calls are QA driving the TUI via the loop's own tools and checks/m*.sh (no tools/ item, ruling stands); rebuild the gitignored root `./qwenban` (`go build -o qwenban .`) before any check that runs it — a stale stray has failed checks before.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- M2's `- [x]` stands: `sh checks/m2.sh` passes today against a freshly fetched pinned reference; no re-verify item needed.
- M3's `TestLevelsMatchPinnedFile` must pass with `QWENBAN_LEVELS_FILE` unset (CI runs `go test ./...`) — default to the embedded `levels/000.txt`; m3.sh overrides with a fresh download. "Never skip" binds m3.sh runs only.
- CI is green on the pushed branch (`openloop ci` exit 0 at 15:51, regression item closed and archived): the old stale-red ruling no longer applies; never weaken or skip the workflow's headless step.
- `openloop ci` prints "ci: green (no CI to judge)" with a push WARN: the sandbox cannot push to origin (access rights) — pushes are the loop's job, never a session's; do not treat the WARN as a defect.
- No tools/ item: the repeated hand jobs are QA playing the TUI via the loop's own `openloop play` and the checks/m*.sh scripts; a new tool would duplicate them.
- m9.sh passes today and M9 is closed/archived: its README keyword-grep weakness was owned by the closed [devops]/[ux] items and QA-passed (the blind release play followed the README) — no strengthening item. The v0.1.0 tag/release is the human's merge push (OpenLoop tags the merge), never a plan item.
- Final review 2026-12-15: verify.sh + m1–m9 run once each on a fresh HEAD build (7f1269c), all pass; plan exhausted with nothing unchecked or blocked, so DONE was created with the evidence — GOAL success criteria 1–4 all observed by these checks plus the QA blind plays in NOTES.md.
