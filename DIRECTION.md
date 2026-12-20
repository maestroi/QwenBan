# DIRECTION

**Focus:** No further increments — all 11 acceptance checks (m1–m11) pass on recorded results; completion is proved by the DONE gate re-running `openloop gate`.
**Parked:** Pushing a `v0.1.0` tag or publishing a GitHub Release — human-only actions after a merge; M11 is judged locally (build prints `0.1.0`, workflow guard/extraction verified, no committed binary).
**Watch:** The blind tester could not tell M9/M10, but the later release-prep session re-ran `sh checks/m9.sh` and `sh checks/m10.sh` directly — do not reopen those areas on the tester's "cannot tell" alone.

**Rulings:**
- Release tag, published release and PR merge are never check criteria; M11 is proved locally (`go build -o qwenban . && ./qwenban --version` prints `0.1.0`, release workflow parses and its tag guard passes for `v0.1.0`), per ACCEPTANCE.md M11 over GOAL.md's "Done means" wording.
- With all 11 recorded checks passing and no unchecked or blocked PLAN items, no fix/re-verify increment is added and PLAN.md is left unchanged; the DONE gate re-runs every check.
- No `wiki/` exists in this repo, so no wiki article ruled anything out and no area was re-planned on wiki authority.
