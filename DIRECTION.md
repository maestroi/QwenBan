# DIRECTION.md

**Focus:** the one step left in the whole goal is a person's: ready + merge PR #3 (branch `openloop/bench-2026-12-16-0204`, OPEN/draft, mergeStateStatus CLEAN, in sync with origin) and OpenLoop tags the merge `v0.1.0`; proof is `sh checks/m7.sh` flipping from its honest `m7: FAIL tag v0.1.0 not pushed` to OK. Everything loop-side is green today (`sh verify.sh`, `sh checks/m1.sh`–`m6.sh`, `sh scripts/release_check.sh` all exit 0; zero tags on origin) — there is no build item behind this; do not invent one.

**Parked:** no new `- [ ]` items. The only unmet GOAL.md criterion (the v0.1.0 release) is gated on the merge+tag, which the loop must never do; the blocked `- [!]` item must not be restated as new work — five prior attempts "kept progress" on it and were reverted. Solver/sound/level-editing stay non-goals.

**Watch:** the loop's failure pattern on this gate — sessions manufacture code/test churn to avoid the honest "nothing to build" verdict, all reverted; HINTS.md (2026-12-16) already ruled "there is no code, test, or check edit to make." A future review that finds origin still tagless and PR #3 still open should output the same verdict, not a new increment.

**Rulings:**
- Pushing a tag and publishing a GitHub Release are a person's/OpenLoop's job, never a loop item; M7 stays one milestone item with check `sh checks/m7.sh`, red honestly until the tag exists.
- m2 is weak: it passes while the per-frame clear (flicker) exists, so the flicker fix and the m2.sh strengthening are ONE item, check `sh checks/m2.sh`, which must fail while the flicker exists.
- The list footer's missing W/S and Esc hints fold into that same fix item (same M2 presentation milestone, both deferred by the ux note) — not a separate item.
- Evidence files already follow `<check>.txt` (`.git/openloop-evidence/m1-m6.txt`); no rename increment needed.
- 2026-12-16 re-plan (lead): all loop-side checks re-run green (verify.sh, m1–m6, release_check.sh); m7 fails solely on the missing tag/Release with PR #3 OPEN/draft/CLEAN and zero tags on origin, so PLAN.md stays unchanged (equivalent blocked line exists, no different loop approach) and no DONE file is created until `sh checks/m7.sh` passes.
