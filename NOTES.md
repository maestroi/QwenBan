
- [solo] 2026-12-16 — built qwenban from an empty repo to a playable 0.1.0.

  Verified (command → real output):
  - `go build -o qwenban .` + `./qwenban --version` → `0.1.0`, exit 0 (checks/m1.sh: "m1 OK: build succeeded, --version prints 0.1.0 (exit 0)").
  - `go test -run 'TestLevelsMatchBoxoban|TestLevelsShape'` → PASS, all 100 built-in levels diffed row-for-row against puzzles 0–99 of the pinned 000.txt fetched live from commit 78011d8 (checks/m2.sh: "m2 OK: all 100 levels match the pinned Boxoban file").
  - headless: `--headless --level 1 --moves X` → one error line, exit 1; committed solution → 10 rows + `solved`, exit 0 (checks/m3.sh OK). All 100 vectors in testdata/solutions.txt were search-generated (BFS; A* for puzzle 46) and each prints `solved` under `--headless`.
  - `openloop play` MVP: list → Enter → level-1 board = puzzle 0; Up pushes (`#####$$###`, `moves 1  pushes 1`); `u` undoes; `r` restarts; Esc + Down×30 + Enter → `Level 31/100`; q quits (checks/m4.sh: "play: 25 steps passed").
  - `openloop play` solve+advance: 23 arrow presses → `Solved in 23 moves, 15 pushes. Enter: next level`; Enter → level-2 board = puzzle 1; u/r still work (checks/m5.sh: "play: 41 steps passed").
  - bad inputs: `--level 0/-5/101/abc`, `--bogus`, `--moves X`, `--headless` without level → each exit 1, exactly one line, no panic; blocked move `--moves l` leaves the board byte-identical (checks/m6.sh OK).
  - `openloop play` quit: q from list and from a level → exit 0, shell answers, no qwenban residue on the restored screen; tmux resize 80x24→80x40 redraws the list viewport (22/100 → 38/100 shown), resize to 60x20 mid-level keeps board+status intact (checks/m7.sh OK).
  - `--level 7` starts level 7 directly; its board matched puzzle 6 of 000.txt row for row (openloop play screen vs file).
  - `./verify.sh` → "verify: OK"; `openloop gate` → "gate: every acceptance check passes".
  - release provenance, local only: tag v0.1.0 present; worktree build at that tag prints 0.1.0; ci.yml/release.yml carry the required steps; levels/LICENSE is Apache-2.0; README covers install/keys/headless/source+licence (checks/m8.sh OK).

  Not verified / caveats:
  - the real GitHub Actions run and the published Release — nothing was pushed (tag push/merge/release belong to a person); the CHANGELOG awk extraction and the CI headless steps were exercised locally instead.
  - cursor visibility after quit is proven indirectly (alternate-screen exit + `?25h` on the quit path, shell alive after `q`); tmux capture-pane cannot show the cursor glyph.
  - `openloop play` runs at its default 80x24; viewport behaviour was additionally checked at 80x40 and 60x20 via tmux resize.
  - published Boxoban solution files are not used (unverified upstream); solutions are search-generated and committed, proven by `solved` on all 100.

- [ux] 2026-12-16 — first play, blind, real tmux 100x40 via `openloop play`; 15 numbered screens in .git/openloop-evidence/ux/1216-0929-First-play-a-fresh-tester/.
  Played: `./qwenban` (no args) → list with on-screen keys; S/W select, Enter → level; solved level 1 with 29 arrow presses → `Solved in 29 moves, 13 pushes. Enter: next level` (06-solved), Enter → Level 2/100 = puzzle 1 (10-level2), `u` after solved → moves 28 (15-undo-after-solved), `r` → 0 (08), wall move blocked at moves 0, WASD moves, Esc → list (09), `q` → ended exit 0, shell answers; `--version` → 0.1.0; `--level 0/101`, `--bogus`, bad move letter → one line, exit 1; headless same solution → `solved` exit 0, boards row-identical to TUI; flicker: 1 clear on entry + alt screen only, no per-frame clears; list scrolls (12-list-scroll), `--level 100` draws (13).
  Milestones: M1 met, M2 met (L1=puzzle 0, L2=puzzle 1 spot-checked row-for-row), M3 met, M4 met, M5 met, M6 met, M7 met for quit-restore (resize redraw not run by me — cannot tell), M8 cannot tell locally (no push).
  Ranked gaps: 1) `--help` prints `qwenban: flag: help requested` exit 1 — Go boilerplate, not a key list (keys are on screen; minor). 2) list shows 38 of 100 at 40 rows, no PgUp/PgDn/Home/End — selection scrolls fine, whole set not visible at a glance. Nothing stops play; no fix items (no `- [x]` items in PLAN.md).
