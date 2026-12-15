# DIRECTION — qwenban

**Focus:** M6 — undo and restart in the TUI: `u` undoes the last move (pushed box comes back), repeatable to the start; `r` resets; both keep working after the solved line; derive the level-1 solution and record it in checks/m6.sh (`SOLUTION=...`) as part of the item (m6.sh fails today with "M6 FAIL: level-1 solution not recorded yet"). Proven by `sh checks/m6.sh` exiting 0.

**Parked:** M7/M8/M9 and release packaging until M6 lands (M7 reuses M6's recorded solution per the standing ruling); do not touch CI or the workflow (green; never weaken or skip its headless step). The three `[ux]` plays are human plays with no command check — they do not gate M6 and must not be turned into fix items.

**Watch:** M1–M5 all green and QA-verified; no repeat-failure pattern to attack. The 9 hand `openloop play` calls in 4 sessions were QA driving the TUI — sessions should use the existing checks/m*.sh scripts and `openloop play` itself, not new tools (no tools/ item). The real M6/M7 risk is deriving a level-1 solution from puzzle 0 of the pinned file (no published solution string exists in the repo): derive it from the Sokoban rules on the reference rows, never from the program's own output.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- M2's `- [x]` stands: `sh checks/m2.sh` passes today against a freshly fetched pinned reference; no re-verify item needed.
- M3's `TestLevelsMatchPinnedFile` must pass with `QWENBAN_LEVELS_FILE` unset (CI runs `go test ./...`) — default to the embedded `levels/000.txt`; m3.sh overrides with a fresh download. "Never skip" binds m3.sh runs only.
- M6 records the level-1 solution in `checks/m6.sh`; M7 reuses it if M6 landed first — solution derivation is not a separate item.
- CI is green on the pushed branch (`openloop ci` exit 0 at 15:51, regression item closed and archived): the old stale-red ruling no longer applies; never weaken or skip the workflow's headless step.
- All ground-truth checks pass again at this review (`./verify.sh`, `sh checks/m2.sh`–`m5.sh` OK; `openloop ci` exit 0), and m6 fails only on the unrecorded solution M6 itself records — so PLAN.md is unchanged; next work is M6, then M7 (MVP M5 is done).
- `openloop ci` prints "ci: green (no CI to judge)" with a push WARN: the sandbox cannot push to origin (access rights) — pushes are the loop's job, never a session's; do not treat the WARN as a defect.
- Dropped prior rulings as no longer applying: the "all checks pass, next work is M4 then M5" note (M4/M5 landed and are green) and the m4.sh-strengthening ruling (m4.sh was tightened 2026-12-15; no open weakness).
