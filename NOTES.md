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
- [ux] 2026-12-17 first play, blind: `go build -o qwenban .` per README -> OK; `--version` -> `qwenban 0.1.0`; `--help` -> `qwenban: unknown flag --help` exit 1 (GOAL's unknown-flag rule; later: a --help usage line).
- [ux] `openloop play`: list -> Enter -> level 1 rows match ACCEPTANCE's quote; `Up` -> `moves 1 pushes 1`, `u` -> 0, `r` -> 0, `Down` into wall counts 0; first try typed the README headless letters (`uuuu...`) — in the TUI `u` is undo, not up (docs are clear, my error); WASD form `wwwwsssdwwwwdsdwawaaasd` -> `Solved in 23 moves, 15 pushes. Enter: next level` (game counts pushes itself; README example carries 10 upper-case letters); Enter -> `Level 2/100`; Esc -> list with selection on `[  2]`; q -> exit, old screen + prompt restored (echo answers).
- [ux] session 2: `u` after solve -> `moves 22 pushes 14`, `r` -> 0; Esc from list quits exit 0; `--level 100` / `--level 2` open directly; headless README example -> `solved` exit 0; `--level 0/101/x`, `--foo`, `--moves X/w` -> one-line error exit 1; `go test ./...` all ok; saved screens column-0 aligned, no row drift.
- [ux] milestones: M1 met, M2 met, M3 met (go test green + level 1 rows match), M4 met, M5 met, M6 met except resize = cannot tell (play tool has no resize step; NOTES claims it works), M7 cannot tell (no push/tag; README + LICENSE present as described).
- [ux] top gap (fix filed): every keypress redraws with a full-screen clear — `script -q -c './qwenban --level 1'` + keys `wwww` -> 6 `\e[2J` (2 at entry + 1 per move), 8 keys -> 10; flicker while playing, breaks GOAL "redrawn in place" convention; NOTES' "draw now clears the alternate screen first" is the cause.
- [ux] later: `--help` usage; two back-to-back clears at entry; no pause key (Sokoban needs none).
