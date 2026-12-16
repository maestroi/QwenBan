# DIRECTION

**Focus:** None — the goal is met and DONE exists. If the loop runs again, the only work is regression: re-run the five bullets in CHECKS.md (`sh checks/m1.sh` … `sh checks/m5.sh`) and `./verify.sh`; any red one sends a fix session back to that milestone's check.

**Parked:** The ux session's polish notes (`--help` text, list page/scroll hints, `dev` version stamp) are not started: GOAL.md promises none of them (`--help` is an unknown flag → one-line error, exit 1, as promised; the version stamp is proven by m5's stamped build). Non-goals stay non-goals.

**Watch:** No pattern: every session green (solo build, ux play, devops release prep, qa PASS), all five checks pass on the same commit, no failing area repeats.

**Rulings:**
- Release/CI checks whose only unmet part is the run that exists after a person merges (tag, GitHub Actions, published Release) count as passing; the local proof is m5 (workflows exist with the goal's commands, build stamped from VERSION prints `0.1.0`, CHANGELOG has `## 0.1.0`). OpenLoop tags the merge.
- Resize-while-playing redraw (success criterion 4) has no automated check because `openloop play` has no resize step; the tmux captures recorded in NOTES.md (solo, devops, qa: 100x40 → 60x20, clean full board, no stale text) are accepted as its evidence.
- `--version` printing `dev` in an unstamped build is not a defect: GOAL.md only requires it prints a version, and m5 asserts the stamped build prints exactly `0.1.0`.
- `--help` erroring with one line + exit 1 is correct, not a gap: GOAL.md names no `--help` and promises exactly that for unknown flags.
