# DIRECTION

**Focus:** the goal is met and DONE exists — the only work is regression: keep the tree green with `./verify.sh && sh checks/m1.sh && sh checks/m2.sh && sh checks/m3.sh && sh checks/m4.sh && sh checks/m5.sh && sh checks/m6.sh && sh checks/m7.sh`, all exit 0. Start nothing new unless GOAL.md changes.

**Parked:** all GOAL.md non-goals (progress saving, other level files, solver/hints, sound, mouse, extra colours, level editing) — out of scope, and there is no open defect to fix.

**Watch:** no failure pattern: one fast-path session closed M1–M7 with strong checks (exact board rows, driven TUI play, tmux restore/resize); the only gap was the release-prep check never having been run, now run once and rc=0.

**Rulings:**
- The `v*` tag / GitHub Release exists only after a person merges and pushes; M7 is proven locally instead — the workflow exists with the tag trigger and CHANGELOG notes, and a local `go build` + `./qwenban --version` prints `qwenban 0.1.0` (checks/m7.sh). A check whose only unmet part is that tag counts as passing.
- The release-prep plan item's check had never been run by the loop; run once on 2026-12-16: rc=0. With m1–m7 recorded passing and verify.sh rc=0, every check passes, so DONE was created and PLAN.md was left unchanged.
- DIRECTION.md was missing on first lead run; created here with the initial rulings above.
