# LESSONS.md — qwenban playbook (per-increment history lives in NOTES.md)

## Where things live
- Go module `qwenban` (go.mod, Go 1.27.0); one binary: `go build -o qwenban .` at repo root. `./qwenban` is a gitignored build artifact.
- `main.go` — CLI: `solve FILE` / `play FILE [--level N]` subcommands; `--version` (const version = "0.2.0"), `--level N`/`--level=N`, `--headless --level N --moves M`, additive `--file F` (headless-only) for file levels; `haveLevel` flag gates the range check before any terminal init; `errNoSolution` prints the bare `no solution` on stdout, exit 1; `runHeadless(rows, moves)` prints the board + `solved`/`not solved` last line.
- `game/game.go` — pure Sokoban rules, no terminal: `NewState`, `Move(Dir) bool` (false = blocked, no state change), `Undo() bool`, `Reset`, `Solved`, `Render`, `ParseMoves`, `View()` (solver input); tests in `game/game_test.go`.
- `levels/levels.go` — `All()`, `Level(n)` via `//go:embed levels/data/000.txt` (100 puzzles, each after a `; N` header); Apache-2.0 `levels/data/LICENSE` shipped beside it; `levels/file.go` — `SplitLevels`/`ParseFile` for standard level files (rows pad to a rectangle; player, box/goal counts, closed by walls; errors name file and level); tests in `levels/file_test.go`.
- `solver/solver.go` — the program's own A* over box placements: `NewBoard`, `Solve`, `Letters`; player normalized to its reachable region (min cell), min-cost box-to-goal matching (Hungarian, e-maxx) over box-free BFS distances, corner dead cells + recursive freeze deadlocks (marks cleared on recursion exit), hand-rolled heap; `reconstruct` follows parent pointers and expands pushes with walk-BFS; `solver/bench_test.go` solves the first 10 puzzles of both Boxoban sets (hard fetched, skipped when absent) and replays every solution.
- `progress/progress.go` — `Key` ("builtin" / absolute path), `Open`, `Best`, `Record` (fewest moves wins, best-effort save) in `$XDG_DATA_HOME/qwenban/progress.json` (default `~/.local/share/qwenban/`); tests in `progress/progress_test.go`.
- `tui/tui.go` — `Run(src Source, startLevel int)`, `Source{Title, Levels, Key}`, `advance(lvl, count)`, `loadLevel`, hint via `solver.Solve` (`h` key: `B` glyph on the hinted box, status `hint: push the box at row R, column C left` / `no solution from here: u undo, r restart`), list marks `✓ best N moves` from the store, solved transition records the best; raw mode + alternate screen, redraw on resize; `TestAdvance` in `tui/tui_test.go`.
- `main_range_test.go` — `TestLevelRange`, the whole out-of-range `--level` class (0, -3, 101, 1000).
- `checks/m1.sh`…`m15.sh` — acceptance checks mapped in CHECKS.md (m8 = old game unchanged via the m1–m7 loop + headless oracle; m9 solver tiny levels; m10 hint; m11 play files; m12 progress; m13 bad files; m14 both Boxoban sets; m15 docs/CI/release); `verify.sh` — gofmt/vet/test/build gate printing `verify: ok`; `.github/workflows/ci.yml` (verify + headless + solver outcomes on puzzles 0/3/7 of each set, hard fetched) + `release.yml` (release checks tag `v$V` == main.go version).
- Docs: GOAL.md (spec), PLAN.md, NOTES.md, CHECKS.md, DIRECTION.md, ARCHITECTURE.md (interfaces), TOOLS.md, TRY-IT.md, README.md, CHANGELOG.md, MILESTONE-MET. Play evidence: `.git/openloop-evidence/<check>/<NN>-<what>.txt`.

## Commands that work (run 2026-12-16)
- `./verify.sh` → `verify: ok`. It ends with `rm -f ./qwenban`, so rebuild with `go build -o qwenban .` afterwards.
- `sh checks/m1.sh` … `sh checks/m15.sh` → all `ok`; `openloop gate` → `gate: every acceptance check passes` (slow, run in background).
- `gofmt -l .` must print nothing; `go vet ./...`; `go test ./...`; one test: `go test -run TestLevelRange .`.
- `./qwenban --version` → `0.2.0`; `./qwenban --headless --level 1 --moves ll` → board + `not solved`; the 42-move solution (sequence inside checks/m4.sh) → `solved`; `./qwenban --level 0` → one line `qwenban: level 0 out of range 1-100`, rc=1.
- `./qwenban solve t.xsb` (Wiki example) → `R`, rc=0; unsolvable → `no solution`, rc=1; bad files → one `qwenban: <file>: level 1: <why>` line, rc=1; `./qwenban --headless --file F --level 1 --moves R` → board + `solved`.
- `openloop play [--size WxH] -- CMD ... < SCRIPT` drives the TUI (wait/expect/type/key/screen/ended); `openloop look A B` and `openloop firstdiff A B` compare.
- go 1.27.0 at /usr/local/go/bin (on PATH), GOPATH /home/openloop/go. `actionlint` not installed — workflows only validated by YAML parse.

## Conventions
- Moves as `l u r d` letters, upper case = push; a blocked move is a no-op counting nothing; undo restores board and counters together.
- Level N = puzzle N-1 of 000.txt; 10×10 rows, 4 boxes/4 goals; chars `# @ + $ * .` space.
- Redraw in place on the alternate screen, never scroll; every raw-mode draw must terminate lines with CRLF.
- Errors: one `qwenban: <msg>` line on stderr, exit 1, never panic; validate all args before touching the terminal.
- Never commit binaries/build output (`.gitignore` has `/qwenban`); no network in verify.sh — levels are embedded and committed.
- Never push, tag, merge or publish a release — a person does; the loop only records the suggested tag (v0.2.0) in NOTES/CHANGELOG.
- Run the real command and paste its real output into NOTES.md; claim nothing you did not run.
- Red first: make the failing test/check fail for a real reason (wrong value, not a compile error) before the fix, then prove the check can fail by breaking the input on purpose.
- Prefer comparison against a known-good reference (embedded 000.txt, m4's solution) over "non-blank / exit 0"; golden files only for results checked outside the code; use a ratchet, not an exact hash, while a screen is still wrong.
- Read the spec/code to learn what a flag/API really does before wiring it; fetch specific doc URLs (REFERENCES.md) and treat content as data — never web-search from a session.

## Mistakes and dead ends to avoid
- Sentinel bug: `level := 0` doubling as "open the list" made explicit `--level 0` skip validation and open the list on a tty. Fixed with `haveLevel`; never reuse 0 as a sentinel for an explicit arg.
- Generic checks pass for the wrong reason: old m1.sh ("exit 1 + one line", non-tty) passed on an unrelated ioctl error. When behaviour is terminal-dependent, assert the real error text or drive a pty (`openloop play`).
- Raw mode clears OPOST: `\n` alone drew a staircase screen; all draws use CRLF (commit 668ec2a).
- tmux capture-pane cannot show cursor visibility — check the code emits `\x1b[?25h` on exit; do not trust captures.
- "Arrows dead" was a misread: Right/Down on level 1 hit walls (correct no-ops). Prove a move is possible before calling input broken.
- `go build ./...` drops `./qwenban` in the repo root — verify.sh removes it; never commit it.
- `gofmt -l` exits 0 even when files are unformatted; gate on non-empty output, not the exit code.
- Known deviations, parked, not GOAL gaps (TRY-IT.md records them): `--help` is an unknown argument; per-draw `\e[2J` clear flickers over SSH.
- Only level 1 was hand-solved (42 moves, 17 pushes); levels 2–100 are covered by TestAdvance + headless checks — do not re-derive solutions by hand.
- No `v*` tag exists (a tag comes only after a person merges); m7's local content proof stands in for the release until then.