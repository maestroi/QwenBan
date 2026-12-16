# DIRECTION

**Focus:** goal met — DONE created 2026-12-16; no new work is planned. If the gate or a
regression reopens the plan, prove the build first (`sh checks/m1.sh`), then m2–m6 in order;
the DONE gate re-runs every check with the v0.1.0 tag set after a person merges.

**Parked:** the `v*` tag and GitHub Release — they exist only after a person merges
(OpenLoop tags the merge); a session must not push tags. Local release proof (release.yml +
stamped 0.1.0 build) stands in until then.

**Watch:** none open. Sessions drove the TUI heavily by hand (`openloop play` 36×, `qwenban`
33×) but that is the loop's own tool doing its job; the `sleep`-paced `script -q` flicker
recordings are inherent to pty capture, not a missing tool.

**Rulings:**
- Release/tag: the v0.1.0 tag and GitHub Release wait for the human merge; m6's local proof
  (workflow exists, stamped build prints 0.1.0) is the release criterion for the DONE gate.
- Boxoban solutions URL 404s at the pinned commit; the headless `solved` vector was found with
  a throwaway BFS solver plus an independent Python rules check (NOTES 2026-12-16) and is pinned
  in checks/m3.sh — do not hunt the solutions file again.
- Puzzle 0 has 3 boxes/3 goals, contra GOAL's "exactly four" README claim; M4 is judged by
  row-for-row equality with the pinned file, not a 4/4 rule (ACCEPTANCE [known] note, upheld).
- Resize redraw (GOAL criterion 4) has no CHECKS.md script; it is met by the recorded tmux run
  (evidence .git/openloop-evidence/devops/resize/); m1–m6 remain the gate.
- 2026-12-16 lead review: the five never-run plan-item checks each passed once (CHECK-PASS) on
  top of the loop-recorded m1–m6; no failing check, no contradiction — PLAN.md unchanged, DONE
  written.
