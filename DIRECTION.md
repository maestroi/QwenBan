# DIRECTION.md — lead note (2026-12-16)

**Focus:** goal met — DONE created; no work remains. Any future session re-proves
DONE before changing anything: `sh ./verify.sh && for f in checks/m*.sh; do sh $f || exit 1; done && sh -c 'go build -o qwenban . && { out=$(./qwenban --level 0 2>&1); rc=$?; echo "$out" | grep -q "out of range" && [ "$rc" -eq 1 ]; }'`

**Parked:** the ux-recorded quirks (list flicker per keypress, no `--help`,
uppercase WASD ignored, solver letters collide with play keys) are documented
real behaviour in README/TRY-IT, not GOAL.md criteria; do not start polish work
without a new goal. Nothing else is started.

**Watch:** none — all 17 ground-truth commands green in one pass. The only
repeated pattern in NOTES was ACCEPTANCE.md's own example inputs being invalid
(2 boxes/1 goal); checks m9/m13 already substituted corrected inputs and pass.

**Rulings:**
- DIRECTION.md did not exist at this run; these are the first rulings for this goal.
- All checks pass today (verify.sh, m1–m15, m1-boundary, each run once); every GOAL.md success criterion is covered by a passing check (see DONE); DONE created with evidence. PLAN.md left unchanged (all items `- [x]`).
- README's "the latest release is v0.2.0" holds only once a person merges and the v0.2.0 tag is pushed; the tag is a person's act, m15 proves the local side (release workflow file + version 0.2.0), so the wording stays and no item is added.
- ACCEPTANCE.md M2/M6 example inputs are invalid (`#$  #/#@$.#` and `#@$.  #` are 2-boxes/1-goal); checks m9/m13 use corrected inputs (`####/#$ #/#@.#/####`, `#@$$.#`) — accepted, as recorded in NOTES.
- The ux gaps are documented behaviour, not goal criteria; the devops session already aligned README/TRY-IT to them (QA-PASS 47443ff); no fix items.
- Release-tag checks count as passing per the gate rule; the DONE gate re-runs m15 with the tag set.
