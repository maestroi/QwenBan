# DIRECTION

**Focus:** None — the project is complete: all 9 checks pass (m1–m8 loop-recorded, `sh verify.sh` → `verify: OK`, devops release-prep rc=0) and DONE holds the evidence. The DONE gate re-runs the checks with the v0.1.0 tag set.

**Parked:** GOAL.md non-goals (solver, sound, colours, level editing, saving, other level files) stay out. No new features.

**Watch:** The one pattern this project produced — a green check proving nothing (m5's vacuous pass) — is fixed and QA-tested with negative runs; keep the step-count-guard rule for any future check script. No open root cause remains.

**Rulings:**
- The GOAL.md "Done means" release (`v*` tag, GitHub Release) exists only after a person merges; it counts as met via the local proof already run (release.yml parses, tag-vs-manifest check, local v0.1.0 build prints `qwenban 0.1.0`); the DONE gate re-runs it with the tag set.
- The devops release-prep check (`test -s README.md && test -s CHANGELOG.md` + TRY-IT ancestry) passes rc=0 as of 1220 lead run; its `[x]` stands.
- m5's vacuous pass is a weak-check defect, not a product defect: the product behaviours were proven by m6/m7 plays and the first-play tester; the fix item rewrites the script, it does not re-plan the game.
- 2026-12-20 lead: all checks pass (8 loop-recorded + verify.sh + the never-run devops check rc=0); every GOAL.md criterion and ACCEPTANCE milestone M1–M8 is met, so DONE was created with the evidence and PLAN.md left unchanged.
- ux's `--help` gap note is not a goal item: GOAL.md names only `--version` and treats unknown flags (incl. `--help`) as a one-line error rc 1, which m1/m8 already prove; no increment added.
