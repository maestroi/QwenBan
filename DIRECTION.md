# DIRECTION

**Focus:** the goal is met and DONE exists — the only work is regression: keep the tree green with `./verify.sh && sh checks/m1.sh && sh checks/m2.sh && sh checks/m3.sh && sh checks/m4.sh && sh checks/m5.sh && sh checks/m6.sh && sh checks/m7.sh && sh checks/g2-m1.sh && sh checks/g2-m2.sh && sh checks/g2-m3.sh && sh checks/g2-m4.sh && sh checks/g2-m5.sh && sh checks/g2-m6.sh && sh checks/g2-m7.sh`, all exit 0. Start nothing new unless GOAL.md changes.

**Parked:** all GOAL.md non-goals (reverse mode, RLE levels, editor, online downloads, optimal solutions); also the ux-ranked polish gaps (`--help` usage line, `1 moves`/`1 pushes` grammar, hint line replacing the status row) — not GOAL.md criteria, and no open defect.

**Watch:** no failure pattern: one solo session closed M1–M7 with strong checks (timed solves, TUI replays driven from the solutions, exact hint/error strings), then ux and release-prep both judged green; goal 0.1.0's checks still pass as regression.

**Rulings:**
- The `v*` tag / GitHub Release exists only after a person merges and pushes; M7 is proven locally instead — the release workflow exists in `.github/workflows/ci.yml` with the tag trigger and CHANGELOG notes, and a local `go build` + `./qwenban --version` prints `qwenban 0.2.0` (checks/g2-m7.sh). A check whose only unmet part is that tag counts as passing.
- 2026-12-16 lead run: the loop recorded 15/15 checks passing (verify.sh, m1–m7, g2-m1–g2-m7) with no failing or never-run check, so no check was re-run, PLAN.md was left unchanged (no unchecked or blocked items exist), and every GOAL.md success criterion is met by a recorded check — DONE created with that evidence.
- Goal 0.1.0's DONE and DIRECTION.md were removed by the goal switch (archived under `goals/01-qwenban-a-sokoban-game-written/`); this goal's DIRECTION.md is created here, so the archived rulings are not carried over except the release-tag one above, which still holds.
- The ux tester's ranked gaps (`--help`, plural grammar, hint/status row) are polish after the MVP and not GOAL.md criteria: parked, no plan items added for them.
