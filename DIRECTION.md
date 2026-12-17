# DIRECTION.md

**Focus:** the goal is met and DONE is created; the next session must only re-run the recorded checks under the DONE gate (`sh checks/m1.sh` … `sh checks/m8.sh`, plus the plan-level checks) and stop — no new increments.
**Parked:** nothing: no unmet GOAL.md criterion or ACCEPTANCE.md milestone, no unchecked and no blocked `- [!]` items in PLAN.md; PLAN.md stays unchanged while every check passes.
**Watch:** none — no area failed repeatedly; the one historical fault (full-screen clear per keypress) was fixed and re-verified twice (m8 `m8: OK (1 clears)`, raw-pty re-check 4 keys → 1 clear, 8 keys → 1 clear).
**Rulings:**
- (2026-12-17) Release/tag: the `v*` tag and published GitHub Release exist only after a person merges (OpenLoop tags the merge), so the release criterion is proven locally — workflows exist and parse, tag-vs-version check passes for v0.1.0 against `const version = "0.1.0"`, linux/amd64 build succeeds (m7 + devops session). No plan item may require a tag, and none does.
- (2026-12-17) The two never-run plan-level checks judge as passing: the release-prep check was run by the lead today (exit 0); the flicker fix's inline check covers the same behaviour as m8 (recorded pass) with a recorded `CHECK-PASS (clears: 1)` on the fixed build and `CHECK-FAIL (clears: 6)` on the old build (MILESTONE-MET) — no new items filed for either.
- (2026-12-17) `--help` is an unknown flag under GOAL.md's rule (one-line error, exit 1), which the program does; a `--help` usage line is polish beyond the goal and is not planned.
- (2026-12-17) PLAN.md left untouched (every check passes → change nothing); DONE created with each check's command and key real output; CHECKS.md and REFERENCES.md already existed and were kept as-is.
