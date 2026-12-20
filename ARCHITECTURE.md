# ARCHITECTURE

Module `qwenban`, built with `go build -o qwenban .` at the repo root. Go
1.27, standard library plus `golang.org/x/term` (raw terminal mode).

## Modules and jobs

- Root `main` package:
  - `main.go` — CLI flag parsing (`--level N`, `--version`, `--headless`,
    `--moves STR`; one-line errors, exit 1) and headless play
    (`headlessRun`: prints the final board rows then `solved`/`not solved`).
  - `ui.go` — terminal UI: alternate screen, raw mode via `x/term`, level
    list 1-100, board view with status and key lines, undo/restart, solved
    chain to the next level (back to the list after 100), SIGWINCH redraw,
    terminal restored on exit. Keys are parsed from raw bytes; a lone Esc is
    told apart from an arrow sequence with a short timeout.
  - Version lives in `var version = "0.1.0"`, overridden by the release
    workflow with `-X main.version=${TAG#v}`.
- `sokoban/` — pure game logic: `New` parses standard chars, `Move` steps and
  pushes (blocked = false, no counters), `Undo`/`Restart` with saved
  counters, `Solved`, `Rows` renders `# @ + $ * .` space, `ParseMoves` reads
  `l u r d` in either case. No terminal, no deps.
- `levels/` — the 100 built-in Boxoban levels via `go:embed` of
  `boxoban000.txt` (puzzles 0-99 verbatim, `; N` headers); `Count()` and
  `Level(n)`. Nothing else.

## Dependencies

root -> levels, sokoban, x/term; levels -> embedded data only; sokoban ->
stdlib only. Logic never imports the UI.

## Data, tests, checks

- `levels/boxoban000.txt`: puzzles 0-99 of the pinned Boxoban file (commit
  78011d8c86ad423bfb2e1005012393b4c3c24409, see REFERENCES.md);
  `levels/LICENSE` (Apache-2.0) shipped next to it.
- Tests beside code: `sokoban/sokoban_test.go` (rules, undo, restart,
  parsing), `levels/levels_test.go` (100 levels, 10x10, 4 boxes/4 goals;
  fetches the pinned URL and compares rows; LICENSE present), root
  `main_test.go` (flags, headless board/solved/blocked/bad letter with a
  recorded level-1 solution: 23 moves, 15 pushes) and `ui_test.go` (list
  navigation, undo/restart after solved, after-100 -> list).
- Reference data is fetched at test time from the REFERENCES.md URLs, never
  committed as build output.
- Checks: `verify.sh` (build/vet/gofmt/test); `checks/m1.sh`..`m8.sh` per
  ACCEPTANCE.md milestones, listed in CHECKS.md; CI
  `.github/workflows/ci.yml` (push/PR: `./verify.sh` plus headless checks,
  cached Go modules) and `.github/workflows/release.yml` (`v*` tag: tag must
  match the manifest version in `main.go`, linux/amd64 binary, CHANGELOG
  section as release notes).