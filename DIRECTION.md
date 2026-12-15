# DIRECTION — qwenban

**Focus:** M4 — tui.go: the alternate-screen level list 1–100 (default colors), Up/Down and W/S move the selection, Enter opens the level, q/Esc restores the terminal exactly; main.go's non-headless path is still a stub ("level playback is not implemented yet", main.go:41). Proven by `sh checks/m4.sh` exiting 0 (fails today: no TUI exists).

**Parked:** M6/M7 solution derivation, M8, M9 and release packaging, and the [ux] plays — the product is not yet usable by a person until M5 (MVP) lands, so no frontend work may start before M4 and no packaging before M5; do not touch CI or the workflow (green since 15:51).

**Watch:** The stale-red CI pattern is resolved (green on the pushed branch, regression item closed) — do not re-litigate it; any future red is a fresh defect against pushed HEAD. The pattern that remains is frontend-only: headless play, level data and CI are all green while the intended frontend is a stub, so every remaining acceptance weight is M4–M8. Note m4.sh's bar is thin (`expect ##########`); recorded weak in CHECKS.md.

**Rulings:**
- Pinned Boxoban 000.txt (commit 78011d8) verified fetchable and its puzzle 0 matches ACCEPTANCE.md's recorded rows (1000 puzzles); M3's reference data is trustworthy.
- M2's `- [x]` stands: `sh checks/m2.sh` passes today against a freshly fetched pinned reference; no re-verify item needed.
- M3's `TestLevelsMatchPinnedFile` must pass with `QWENBAN_LEVELS_FILE` unset (CI runs `go test ./...`) — default to the embedded `levels/000.txt`; m3.sh overrides with a fresh download. "Never skip" binds m3.sh runs only.
- M6 records the level-1 solution in `checks/m6.sh`; M7 reuses it if M6 landed first — solution derivation is not a separate item.
- CI is green on the pushed branch (`openloop ci` exit 0 at 15:51, regression item closed and archived): the old stale-red ruling no longer applies; never weaken or skip the workflow's headless step.
- All ground-truth checks pass today (`./verify.sh`, `sh checks/m2.sh`, `sh checks/m3.sh` → OK, exit 0), so PLAN.md is unchanged this run; next work is M4, then M5 (MVP).
- No separate increment to strengthen m4.sh: its weakness is already recorded in CHECKS.md, the MVP check m5.sh asserts exact counters, and three unchecked [ux] items bar new fix-type items; the M4 session tightens m4.sh's assertions as part of its tui.go work.
- Dropped prior rulings as no longer applying: the stale-red CI diagnosis (resolved, CI green) and the meta record of earlier drops (history only).
