# NOTES.md

- [solo] 2026-12-16 — built the whole goal from the fresh repo (docs only).

  Verified (commands and real output):
  - `./verify.sh` → `verify: ok` (gofmt empty, `go vet` clean, `go test ./...`: ok qwenban/game, ok qwenban/levels, ok qwenban/tui, `go build` ok).
  - `sh checks/m1.sh` → `play: 5 steps passed` + `m1: ok`: `--version` prints one line `0.1.0`; `--level 0`, `--level 101`, `--level abc`, `--level`, `--nope` each print one error line, exit 1, no panic; `openloop play` on `--level 5` shows `Level 5/100  moves 0  pushes 0` and the board, q exits 0.
  - `sh checks/m2.sh` → `play: 12 steps passed` + `m2: ok`: list shows levels 1 and 100 (80x120 window), Down+Enter opens `Level 2/100`, Esc returns to the list, q exits; the screen after q contains the pre-run screen contiguously (screen restored).
  - `sh checks/m3.sh` → `play: 23 steps passed` + `m3: ok`: level 1 board matches Boxoban puzzle 0 row for row; Up pushes (moves 1, pushes 1, box lands beside the one at (6,6): `#####$$###`); Left into the wall counts nothing; Down walks (moves 2).
  - `sh checks/m4.sh` → `play: 62 steps passed` + `m4: ok`: u restores board+counters, r restarts, the 42-key solution shows `Solved in 42 moves, 17 pushes. Enter: next level`, u after solving gives `moves 41  pushes 16`, Right re-solves, Enter opens `Level 2/100`.
  - `sh checks/m5.sh` → `m5: ok`: `levels/data/000.txt` + Apache-2.0 `LICENSE` committed; `--headless --level 1 --moves ll` prints puzzle 0's rows + `not solved`, exit 0, blocked moves are no-ops; the 42-move solution prints `solved` in upper and lower case; levels 50 and 100 boards equal puzzles 49 and 99; `--moves X` → one error line, exit 1.
  - `sh checks/m6.sh` → `m6: ok`: tmux-driven; resize 80x24→100x40 mid-level redraws board, status and hint lines whole; after q the pre-run filler text is back on screen and `game exited rc=0`.
  - `sh checks/m7.sh` → `m7: ok`: ci.yml runs on push+PR (gofmt/vet/test/build/headless on levels 1 and 100), release.yml builds linux/amd64 on `v*` and publishes with the CHANGELOG section via `gh release create`; README covers install/keys/headless/source/licence; `./qwenban --version` = `0.1.0`; no binaries committed.
  - Fixed a real rendering bug found by driving the TUI: raw mode clears OPOST, so `\n` alone drew a staircase screen; all draws now use CRLF (commit "fix CRLF in raw-mode draws").
  - Level 1's solution (42 moves, 17 pushes) was derived by hand from the board, then confirmed headless and in the TUI.

  Could not verify:
  - Cursor visibility after quit: tmux capture-pane does not report it; the code emits `\x1b[?25h` on exit and the screen is restored (m2/m6), but the cursor flag itself is not observable in the captures.
  - The CI workflows and the release: not run — that needs a push/tag, which this loop never does; only their local content is checked (m7).
  - Solving levels 2–100 interactively (only level 1 was solved by hand; the "after 100 back to the list" path is covered by the `advance` unit test, not by play).
- [ux] 2026-12-16 — first play, blind (only GOAL.md/README/--help read before playing); evidence .git/openloop-evidence/ux/1216-1501-First-play-a-fresh-tester/01–10.
  - Ran: `./qwenban --help` → `qwenban: unknown argument "--help"` exit 1; `--version` → `0.1.0`; list shows 1–100; `s s Enter` → `Level 3/100`; `Down Down Enter` → `Level 3/100` (selection is reverse-video, invisible in text captures); level 1: `w` pushes (moves 1 pushes 1), `u` restores board+counters byte-identical, `r` → start, `Esc` → list, `q` exits rc=0; level 5: `Right` → moves 1, `Left` → moves 2 — all arrows work (my first "arrows dead" read was wrong: Right/Down on level 1 hit walls, correct no-ops); headless `--level 1 --moves u` → board + `not solved` exit 0; `--moves x` → `not a move: 'x'` exit 1; `--level 101` → `level 101 out of range 1-100` exit 1.
  - Verdicts: M1 not met (`--level 0` opens the list in a tty; non-tty prints `terminal: inappropriate ioctl` — the m1 check only passes non-tty, where that line passes as the "error"); M2 met; M3 met (board 10x10, status/hint lines, wall no-op, push counting all ✓); M4 partial (undo/restart ✓; solved line cannot tell — did not solve level 1 blind); M5 partial (headless smoke ✓; rows-vs-000.txt cannot tell); M6 partial (clean quit ✓; resize cannot tell).
  - Gaps ranked: 1. `--level 0` silently opens the list; GOAL promises one error line + exit 1 for outside 1–100 (confirmed two ways: tty shows list, non-tty ioctl error). 2. Full clear per redraw: `script` recording counts 4 `\e[2J` on level (entry + 2 paced keys) and 5 on list (entry + 3 keys); GOAL convention says redraw in place — flicker over SSH. 3. `--help` is an unknown argument — a person's first instinct gets a terse error; keys live only in the README.
  - No fix items filed: no `- [x]` milestone exists in PLAN.md (no PLAN-archive.md) and no gap stops the play; gaps 1–3 recorded above for the loop.
