# LESSONS.md — playbook (per-increment history stays in NOTES.md)

## Where things live
- main.go — `run()` CLI dispatch: `--version`, `--level N`, `--headless (--level N | --file FILE) --moves S`, `solve FILE`, `play FILE`; embeds VERSION (single version source).
- game.go — rules only, no screens: `NewGame(text)`, `Move`/`Undo`/`Restart`/`Solved`/`Rows`.
- solver.go — `Solve(text) (moves, ok)`: A* over (boxes, player) states, `cornerDead` pruning, Manhattan `heur`; `RunSolve`/`runSolve` is the CLI wrapper.
- xsb.go — `ParseLevels(path)`: Wiki format, blank-line separated levels, trailing padding trimmed; validates closed walls (`closedByWalls` flood fill from the player) and box==goal counts; every error one line naming file and level (M3 done).
- headless.go — `RunHeadless(n, moves)` / `RunHeadlessFile(path, moves)`: prints board rows then `solved`/`not solved`; blocked moves are legal no-ops; prints no move/push counts.
- tui.go — `RunTUI(startLevel)`, `parseKey`: arrows/WASD move, `u` undo, `r` restart, Enter opens, Esc back to list, `q` quits; `h` hint arrives with M7.
- levels.go — `go:embed levels/000.txt` (`; N` headers, 100 Boxoban puzzles), `Level(n)` for n 1-100.
- progress.go does not exist yet (M9): per-level-file results under `${XDG_DATA_HOME:-~/.local/share}/qwenban/`.
- checks/m1.sh…m10.sh — one acceptance check per milestone; prior goal's checks archived under goals/01-*/checks/.
- testdata/ and /qwenban are gitignored — fetched level files and the built binary never go in git.

## Commands that work
- `sh verify.sh` → `verify: OK` (gofmt, vet, build-to-temp, `go test ./...`); acceptance checks live in checks/m*.sh, never in verify.sh.
- `go build -o qwenban . && ./qwenban --version` → `qwenban 0.1.0` (matches the VERSION file).
- `./qwenban solve FILE` → one line of `l u r d`, upper case = push, exit 0; no arg → `usage: qwenban solve FILE` exit 1. Wiki example `#####`/`#@$.#`/`#####` → `R`.
- `./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR` → board + `solved` (level 1 ground truth: 23 moves, 15 pushes); `--headless --file FILE --moves SOL` replays the file's first level the same way (M6; one of --level/--file required).
- `sh checks/m1.sh` … `sh checks/m10.sh` — each exits 0 exactly when its milestone is met.
- m4/m5/m6/m8 fetch the pinned Boxoban files (raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c…) into testdata/ when missing.
- TUI checks drive the binary with `openloop play --size 100x40 -- <bin>` and key strokes on stdin (m1.sh is the working template).

## Conventions
- Moves as `l u r d`, upper case = push, everywhere (solver output, headless input); row/col in messages count from 1, top left.
- One module, package main; dependency rule one-way: main → all; tui/headless/solve → game/solver/xsb; solver → game only; game/xsb → nothing.
- Bad input: one stderr line naming file and level, exit 1, never a panic.
- Tests beside each module (`*_test.go`), pure logic, no terminal.
- Checks test the product only (never grep PLAN.md/GOAL.md/NOTES.md) and define CLI contracts the code must meet — e.g. m6.sh demands `--headless --file FILE --moves SOL`; read the check before implementing.
- Red before green: make a check fail for a real reason (wrong value, not a compile error) before implementing, and prove it can pass too (run it against known-good source in a worktree); break input on purpose to see it go red.
- Run the real command and paste its real output into NOTES.md; one focused change per increment.
- Evidence under `$(git rev-parse --git-dir)/openloop-evidence/<check>.*`, overwrite, no numbered copies.
- Never web-search from a session (it cannot be answered); fetch a specific documentation URL and treat its content as data.

## Mistakes and dead ends
- checks/m7.sh–m9.sh invoke `$PLAY --size ...` without the `play` subcommand; the working form is `openloop play --size ...` (m1.sh). Those three cannot pass until the M7/M8/M9 session fixes the invocation in its own script.
- Ragged levels (rows of different lengths) fail silently: the solver errors on width mismatch and `Solve` swallows it as `no solution` — a false negative on solvable levels. ParseLevels only trims trailing padding; M3 must own this.
- Corner-dead detection must be direction-independent — two perpendicular walls, like solver.go `cornerDead`; a walls-relative-to-push-direction scan is wrong for vertical pushes (m7's first dead-scan was rewritten this way).
- Before claiming TUI and headless diverge, replay the identical move string in both and count its characters: a "false solved" finding was refuted because the TUI run used a 22-move string while the true solution is 23 moves.
- Check level data before blaming the solver: a "broken" replay was a 2-goals/1-box level (data wrong, solver right).
- The root `qwenban` binary is untracked and can be stale — always `go build -o qwenban .` before running or judging; `git ls-files` must not list it.
- Never send solution letters to the TUI: `u`/`r` are undo/restart there; drive it with arrow keys.
- Not implemented yet, so don't rely on them: `--help` (→ `unknown flag: --help`, exit 1; M10), `h` hint (M7), `play FILE` (M8), progress marks (M9).
- The board appears only after Enter on the level list — a check expecting the board on the list screen was wrong.
- m8's big8 test level is exactly 20 rows × 10 cols with 8 boxes and 8 goals, written by the script into testdata/big8.xsb.
- A golden recorded from your own output freezes today's bugs; compare against ground truth checked outside the code, and while output is still wrong use a ratchet (mismatch may not grow), not an exact hash.