# DIRECTION.md

**Focus:** the one step left in the whole goal is a person's: ready + merge PR #3 (branch `openloop/bench-2026-12-16-0204`) and OpenLoop tags the merge `v0.1.0`; proof is `sh checks/m7.sh` flipping from its honest `m7: FAIL tag v0.1.0 not pushed` to OK. Everything loop-side is green today (re-run once each 2026-12-16, third pass: `sh verify.sh`, `sh checks/m1.sh`–`m6.sh`, `go test -run 'TestRelease|TestM7' .`, `sh scripts/release_check.sh` all exit 0; tag probe `git ls-remote --tags origin refs/tags/v0.1.0` → 1) — there is no build item behind this; do not invent one.

**Parked:** no new `- [ ]` items. The only unmet GOAL.md criterion (the v0.1.0 release) is gated on the merge+tag, which the loop must never do; the blocked `- [!]` item must not be restated as new work — five prior attempts "kept progress" on it and were reverted. Solver/sound/level-editing stay non-goals.

**Watch:** the loop's failure pattern on this gate — sessions manufacture code/test churn to avoid the honest "nothing to build" verdict, all reverted; HINTS.md (2026-12-16) already ruled "there is no code, test, or check edit to make." A future session that finds origin still tagless and PR #3 still open should output the same verdict, not a new increment.

**Rulings:**
- Pushing a tag and publishing a GitHub Release are a person's/OpenLoop's job, never a loop item; M7 stays one milestone item with check `sh checks/m7.sh`, red honestly until the tag exists.
- Evidence files already follow `<check>.txt` (.git/openloop-evidence/m1-m6.txt); no rename increment needed.
- 2026-12-16 re-plan (lead): all loop-side checks re-run green (verify.sh, m1–m6, release_check.sh); m7 fails solely on the missing tag/Release with PR #3 OPEN/draft/CLEAN and zero tags on origin, so PLAN.md stays unchanged (equivalent blocked line exists, no different loop approach) and no DONE file is created until `sh checks/m7.sh` passes.
- 2026-12-16 plan-exhausted ruling (lead, second pass): the blocked M7 item is still needed (the release criterion is unmet) but no different loop approach exists — HINTS.md rules out every edit (merge/ready/tag/publish forbidden; loosening m7.sh or weakening tests is a cheat), and the milestone-with-its-own-check already exists as the `- [!]` line — so the "add a different approach" condition fails: no new `- [ ]` item, no restatement; the honest output is "nothing to build, awaiting the person."
- Dropped the two spent m2 rulings (flicker fix + m2.sh strengthening as ONE item; footer hints folded in): that item is `- [x]` and m2.sh is green ("exactly 1 screen clear (on entry)").
- 2026-12-16 lead (third pass): re-ran every named check once each — verify.sh, m1–m6, TestRelease/TestM7, release_check.sh all exit 0; m7 exits 1 with the sole honest missing-tag line and the tag probe is 1, so HINTS.md "change nothing" holds, PLAN.md stays unchanged, no DONE; only edit was tagging the two mechanism checks in CHECKS.md with (M7).
