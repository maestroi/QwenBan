# NOTES

- [solo] 2026-12-17 — built the whole game toward GOAL.md from an empty repo (Go core, embedded levels, TUI, headless mode, CI/release workflows, docs, checks m1–m7).

  Verified (command → real output):
  - `go build -o qwenban .` → OK; `./verify.sh` → `verify: OK`; `go test ./...` → ok (game rules, levels vs pinned file, flags/headless); `gofmt -l .` → empty; `go vet ./...` → clean.
  - `./qwenban --version` → `qwenban 0.1.0`; `--level 0`, `--level 101`, `--bogus` → one line each (`qwenban: level 0 out of range (1-100)`, `... 101 ...`, `qwenban: unknown flag --bogus`), exit 1, no panic.
  - `./qwenban --headless --level 1 --moves x` → `qwenban: invalid move "x" (want l u r d)`, exit 1. `--headless --level 100 --moves l` → board + `not solved`, exit 0. `--headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR` (BFS solution of puzzle 0) → board + `solved`. `--headless --level 100 --moves rurrDrdLdDuuLUlDDlDldR` → `solved`.
  - `openloop play` drove the TUI like a person: list (`[  1]` selection, Down→`[ 11]`, w→`[  1]`, s→`[ 11]`, Enter→`Level 11/100  moves 0  pushes 0`, q→ended); level 1 pushed/blocked/undo/restart (`moves 1 pushes 1` → wall keeps 1 → `u` → 0 → `r` → 0); full 23-arrow solution → `Solved in 23 moves, 15 pushes. Enter: next level` → Enter → `Level 2/100`; level 100 solved → Enter → back to the list; `u`/`r` after solving; Esc → list, Esc → quit.
  - m6 in tmux: `./qwenban --level 5` shows puzzle 4's board and `Level 5/100  moves 0  pushes 0` without a list step; `resize-window` redraws the board in place; after `q` a MARKER-FOUND printed before the game is still on screen and the shell answers.
  - `sh checks/m1.sh` … `sh checks/m7.sh` → all exit 0 (each judged from the product, listed in CHECKS.md).
  - Fixed while verifying: draw left stale rows of the other screen after mode changes (list hints under a board) — draw now clears the alternate screen first; found by driving the TUI. And `u`/`r` on the level list dereferenced the nil level state (panic) — now guarded; `openloop play` presses them on the list (m4).

  Could not verify:
  - A real SSH session's rendering and cursor visibility — checked through local tmux/`openloop play` (text screens); cursor restore is in the code (`term.Restore` + `\x1b[?25h`) but tmux captures text, not cursor state.
  - CI and the release actually running on GitHub — the workflows exist and pass their local proof (m7), but no push and no `v*` tag were made (a person merges and tags; the loop must not).
  - Solvability of levels 2–99 — only puzzles 0 and 99 were BFS-solved here; the rest are untouched by play checks (they are Boxoban puzzles, solvable by construction).