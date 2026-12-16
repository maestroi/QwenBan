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