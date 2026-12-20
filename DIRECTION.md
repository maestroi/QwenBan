# DIRECTION

**Focus:** None — the goal is met: all 17 recorded checks pass (m1–m8, g2m1–g2m8, devops release-prep rc=0), `sh verify.sh` → `verify: OK` (run once by the lead), DONE holds the evidence, PLAN.md has no unchecked or blocked items. The next step is the DONE gate re-running every check with the v0.2.0 tag set; if the gate ever fails, that failure is the only focus.

**Parked:** `--help`/`-h` printing the keys table and pluralising "moves/pushes" (ux's "later:" notes — not GOAL.md requirements); solver optimality (GOAL.md non-goal); no new features.

**Watch:** None — one green pass, no recurring failure area. The single past pattern (m5's vacuous check) was fixed and QA-tested with negative runs; keep the step-count-guard rule for any future check script.

**Rulings:**
- The GOAL.md "Done means" release (`v*` tag, GitHub Release) exists only after a person merges; it counts as met via the local proof already run (release.yml parses, tag-vs-manifest check agrees on 0.2.0, local build prints `qwenban 0.2.0`); g2m8 asserts the manifest version, not the tag; the DONE gate re-runs it with the tag set.
- ux's `--help` gap note is not a goal item: GOAL.md names only `--version` and treats unknown flags (incl. `--help`) as a one-line error rc 1, which m1/m8 already prove; no increment added.
- m5's vacuous pass was a weak-check defect, not a product defect; the rewrite (quoted-heredoc steps + step-count guard) is done and QA-tested with negative runs — a future check script must fail when a step is skipped.
- m8/g2m8's version pin compares against main.go's manifest version (the 0.1.0 hardcode was retired with the 0.2.0 bump); do not re-hardcode a version in a check.
- 2026-12-20 lead (goal 2): all 17 recorded checks pass and `sh verify.sh` → `verify: OK` (run once this session); no code changed since the recorded runs (`git diff --stat 2d129ec..HEAD -- '*.go' checks/ verify.sh .github/ levels/` empty), so they stand at HEAD; every GOAL.md success criterion and ACCEPTANCE milestone M1–M8 is met, so DONE was created with the evidence and PLAN.md left unchanged.
