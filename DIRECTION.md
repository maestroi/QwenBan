# DIRECTION — qwenban goal 02 (solver, hints, own level files, progress)

**Focus:** goal met — DONE created 2026-12-16; no new work is planned. If the DONE gate or a later review finds a failure, attack only the named check; proof nothing regressed: `sh checks/s-m6.sh` (runs m1–m6 + verify.sh).

**Parked:** the ux "later" notes — `h` on an already-solved board gives no feedback, and the list footer omits Esc. Not GOAL.md criteria; do not file them unless the goal changes.

**Watch:** no repeating failure pattern this goal (solo build → two ux fixes → all green). The most-hand-run command `./qwenban` is the product itself; its repetitive jobs (solve+replay loops, TUI driving) are already automated by checks/ scripts and `openloop play` — sessions should use those, no new tool item.

**Rulings:**
- Release tag: pushing `v0.2.0` is a person/OpenLoop step after a merge; the local proof stands in (release.yml parses, its tag-match logic verified, stamped build prints `0.2.0`) and counts as passing per loop rules.
- The two plan fix checks the loop never ran (solve/headless validation of open and later-invalid levels) were run at this review on the current tree and pass (exit 0, one-line errors); QA-PASS notes and MILESTONE-MET agree.
- The ux cosmetic "later" notes are not GOAL.md success criteria, so they are parked, not filed as items.
- No `tool:` item added: checks/ scripts and `openloop play` already cover the hand-run jobs; a new tool would save little.
