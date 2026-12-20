# DIRECTION

**Focus:** No further increments — all 20 recorded checks pass (`./verify.sh` plus `sh checks/m1.sh` … `m11.sh` and `v2-m1.sh` … `v2-m8.sh`); completion is proved by the DONE gate re-running `openloop gate`.

**Parked:** Pushing the `v0.2.0` tag, publishing a GitHub Release, and merging the PR — human actions only; `checks/v2-m8.sh` already proves the local equivalent (version `qwenban 0.2.0`, release guard, CHANGELOG extraction, linux/amd64 build).

**Watch:** One cosmetic flag from the first-play tester (`best 1 moves` should be singular `best 1 move`) — no check pins it and it blocks nothing; do not start polish work while every acceptance check is green.

**Rulings:**
- Release/tag/merge counts as passing on local proof only: `v2-m8` (version 0.2.0, tag guard, CHANGELOG section, linux/amd64 build) stands in for a pushed tag or published release, which only a person can do.
- The loop's recorded results stand in for re-running checks: all 19 acceptance scripts plus `./verify.sh` (20) pass per NOTES.md; the DONE gate re-runs them all.
- No unchecked or blocked PLAN items remain and every GOAL.md success criterion / ACCEPTANCE.md milestone M1–M8 is covered by a passing check, so PLAN.md is left unchanged.
