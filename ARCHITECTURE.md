# ARCHITECTURE

Module `qwenban`, built with `go build -o qwenban .` at the repo root. Go
1.27, standard library plus `golang.org/x/term` (raw terminal mode).

## Modules and jobs

- Root `main` package:
  - `main.go` — CLI: the subcommands `solve FILE` (prints the solution, one
    line of `l u r d`, upper case = push; `no solution` + exit 1 when none)
    and `play FILE` (level list from a file), and the flags `--level N`,
    `--version`, `--headless`, `--moves STR`, `--file F` (headless replay on
    a file's level); one-line errors, exit 1. `headlessRun`/`headlessFileRun`
    print the final board rows then `solved`/`not solved`.
  - `ui.go` — terminal UI: alternate screen, raw mode via `x/term`, level
    list (titled by the level set: `qwenban - levels 1-100 (Boxoban)` for the
    built-ins, `qwenban - FILE  levels 1-N` for a played file) with `✓ best N
    moves` marks, board view with status and key lines, undo/restart, the
    `h` hint (solves from the current position, marks the box `H`, status
    `hint: push the box at row R, column C left`; `no solution from here: u
    undo, r restart` from a stuck position), solved chain to the next level
    (back to the list after the last), SIGWINCH redraw, terminal restored on
    exit. Level sets come from the `source` interface (built-ins or a parsed
    file); progress is recorded on the move that solves a level.
  - Version lives in `var version = "0.2.0"`, overridden by the release
    workflow with `-X main.version=${TAG#v}`.
- `sokoban/` — pure game logic: `New` parses standard chars, `Move` steps and
  pushes (blocked = false, no counters), `Undo`/`Restart` with saved
  counters, `Solved`, `Rows` renders `# @ + $ * .` space, `ParseMoves` reads
  `l u r d` in either case. No terminal, no deps.
- `solver/` — pure search: A* over pushes (canonical player normalisation,
  dead-square and freeze-deadlock pruning, min-cost box-to-goal matching
  heuristic over per-goal push distances), reconstructs the walk between
  pushes and renders `l u r d` (upper case = push). `Solve` for a level,
  `PushFrom` for the next push from any position; `ErrNoSolution` when the
  level (or position) cannot be solved.
- `xsb/` — standard level files (.xsb/.sok/.txt): board rows of `#@$*+. `
  separated by blank lines or non-board lines (titles, `;` comments), rows
  padded to equal width; validates one player, boxes == goals, closed by
  walls. One-line errors naming file and level.
- `levels/` — the 100 built-in Boxoban levels via `go:embed` of
  `boxoban000.txt` (puzzles 0-99 verbatim, `; N` headers); `Count()` and
  `Level(n)`. Nothing else.
- `progress/` — solved results per level file (or `builtin`), JSON in
  `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), one file per
  level file (sanitised base name + path hash); best (fewest moves) wins.

## Dependencies

root -> levels, progress, sokoban, solver, xsb, x/term; levels -> embedded
data only; solver -> sokoban (Move type) + stdlib; xsb, progress -> stdlib
only. Logic never imports the UI.

## Data, tests, checks

- `levels/boxoban000.txt`: puzzles 0-99 of the pinned Boxoban file (commit
  78011d8c86ad423bfb2e1005012393b4c3c24409, see REFERENCES.md);
  `levels/LICENSE` (Apache-2.0) shipped next to it.
- Tests beside code: `sokoban/sokoban_test.go` (rules, undo, restart,
  parsing), `solver/solver_test.go` (Wiki example `R`, deadlocks, mid-position
  pushes, replay-to-solved; first ten puzzles of both Boxoban sets when the
  fetched hard file is present), `xsb/xsb_test.go` (parsing, padding, all
  error kinds), `progress/progress_test.go` (record/reload, per-file stores,
  default dir), `levels/levels_test.go` (100 levels, fetch-compare, LICENSE),
  root `main_test.go` (flags, headless board/solved/blocked/bad letter with a
  recorded level-1 solution: 23 moves, 15 pushes) and `ui_test.go` (list
  navigation, undo/restart after solved, after-last -> list, hint names and
  marks, stuck hint, progress recording, file source title).
- Reference data is fetched at test time from the REFERENCES.md URLs, never
  committed as build output.
- Checks: `verify.sh` (build/vet/gofmt/test); `checks/m1.sh`..`m8.sh` (goal
  1) and `checks/g2m1.sh`..`g2m8.sh` (goal 2: solver, hints, own files,
  progress), all listed in CHECKS.md; CI `.github/workflows/ci.yml` (push/PR:
  `./verify.sh`, headless checks, and the solver on a puzzle of each Boxoban
  set with headless replay) and `.github/workflows/release.yml` (`v*` tag:
  tag must match the manifest version in `main.go`, linux/amd64 binary,
  CHANGELOG section as release notes).