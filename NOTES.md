# NOTES.md

- [solo] 2026-12-16 — built the whole game (GOAL.md). Verified by running, with real outputs:
  - `./verify.sh` → `verify: OK` (gofmt clean, `go vet`, `go build`, `go test ./...` → `ok github.com/maestroi/QwenBan`).
  - `go test ./...` → ok: rules (walk/push/blocked/undo/restart/solved/counters/render); level data (all 100 puzzles 10×10, one player, four boxes, four goals; level 1 = puzzle 0 and level 100 = puzzle 99 hardcoded row for row; range errors); headless (BFS solutions of levels 1/50/100 → solved; blocked move changes nothing; bad letter/level → error).
  - `scripts/check_levels.sh` (fresh curl of the pinned REFERENCES.md URL) → `check_levels: OK — levels 1-100 equal Boxoban puzzles 0-99`.
  - `scripts/headless_check.sh ./qwenban` → `headless_check: OK`: levels 1/50/100 solutions end `solved` exit 0; blocked `l` ends `not solved`; bad letter, `--level 101`, `--level 0`, unknown flag each give one line and exit 1.
  - `openloop play --pace 150ms -- qwenban < play1.script` → `play: 49 steps passed` (exit 0): list Down→`>   2`, Up→`>   1`; Enter → level 1; the 23 arrow keys of solution `UUUUdddrUUUURdrUlULLLdR` → `Solved in 23 moves, 15 pushes. Enter: next level` (counters match the moves made); `u` → `Level 1/100  moves 22  pushes 14`; Right again → solved line back; Enter → `Level 2/100  moves 0  pushes 0`; Left into wall counts nothing; Right pushes (moves 1 pushes 1); `r` restarts; Esc → list on `>   2`; `q` → `ended 0`.
  - Terminal restore: with prior text on the tmux screen, ran the game, `q` → the text is back and the shell answers (`echo SHELL-ALIVE` printed); exit writes `\x1b[?25h\x1b[?1049l` and restores raw mode.
  - Resize: 100x40 → 60x20 redraws the list (viewport 36 → 16 levels, selection kept); resizing mid-level redraws the board, counters kept.
  - `--level 5` starts level 5 directly, Esc → list; `--version` → `qwenban 0.1.0`; the release ldflags route works (`-X main.version=9.9.9-test` → `qwenban 9.9.9-test`); the CHANGELOG awk for release notes extracts `## 0.1.0`; both workflow YAMLs parse.
  - Bugs found and fixed while building: raw mode clears OPOST so frames need CRLF; a trailing newline on a screen-height frame scrolled the title away; a level with no player passed validation.
  - `openloop gate` → `gate: every acceptance check passes`.
  - Could not verify here: a real GitHub Actions run and the published v0.1.0 GitHub Release (pushing a tag is a person's job; workflows and mechanisms are tested locally), and `go install …@v0.1.0` (needs the pushed tag).
