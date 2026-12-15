# LESSONS.md — playbook (per-increment history stays in NOTES.md)

## Where things live
- main.go — `run()` dispatch: `--version`, `--level N` (opens that level), `--headless (--level N | --file FILE) --moves S` (exactly one of --level/--file required), `solve FILE`, `play FILE` (validating stub until M8); the VERSION file is the single source for `--version`; the goal ends at 0.2.0.
- game.go — rules only, no screens: `NewGame(text)`, `Move`/`Undo`/`Restart`/`Solved`/`Rows`; a blocked move is a legal no-op that leaves board and counters untouched (pinned v0.1.0 rule, game_test.go).
- solver.go — `Solve(text) (moves, ok)`: A* over (boxes, player), corner-deadlock pruning, Manhattan heuristic; `Hint(g)` (M7) solves from the rendered board — a corner-frozen off-goal box returns ok=false without searching; `runSolve` reads only `levels[0]` (GOAL: one level per solve).
- xsb.go — `ParseLevels(path)`: Wiki format; rows that are not board rows (`;` comments, titles) are level separators, never board rows; blank-line-separated levels, trailing padding trimmed; validates closed walls (flood fill from the player) and box==goal counts; every error one line naming file and level.
- headless.go — `RunHeadless(n, moves)` / `RunHeadlessFile(path, moves)` share `playMoves`: board rows then `solved`/`not solved`; prints no move/push counts.
- tui.go — `RunTUI(startLevel)`, `parseKey`, `eventLoop` drains every key sequence in each stdin read (`act, n := parseKey(b); b = b[n:]`, pinned by TestEventLoopDrain/tui_drain_test.go); arrows/WASD move, `u` undo, `r` restart, `h` hint (marks the box `X`, status names the push), Enter opens, Esc back to list, `q` quits; list frames render via `listFrameHeight(sel, height)` so they fit the screen.
- levels.go — `go:embed levels/000.txt` (`; N` headers, 100 Boxoban puzzles), `Level(n)` for n 1-100.
- progress.go does not exist yet (M9): per-level-file results under `${XDG_DATA_HOME:-~/.local/share}/qwenban/`.
- checks/m1.sh…m10.sh + picker.sh + idle.sh — one acceptance check per milestone/fix, each exits 0 exactly when met; prior goal's checks archived under goals/01-*/checks/.
- testdata/ and /qwenban are gitignored — fetched level files and the built binary never go in git.

## Commands that work
- `sh verify.sh` → `verify: OK` (gofmt, vet, build-to-temp, `go test ./...`); acceptance checks live in checks/*.sh, never in verify.sh. `openloop gate` runs every check (slow; run in background).
- `go build -o qwenban . && ./qwenban --version` → `qwenban 0.1.0` (matches the VERSION file).
- `./qwenban solve FILE` → one line of `l u r d`, upper case = push, exit 0; no arg → `usage: qwenban solve FILE` exit 1; Wiki example `#####`/`#@$.#`/`#####` → `R`; `;`-headered multi-level files solve their first level only.
- `./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR` → board + `solved` (level 1 ground truth: 23 moves, 15 pushes); `--headless --file FILE --moves SOL` replays a file's first level the same way.
- TUI checks drive the binary with `openloop play --size 100x40 -- ./qwenban < script` (m1.sh is the template; picker.sh uses 60x20); in `printf` one-liners escape newlines as `\\n` or the shell eats them (`bad quoted text`). Flicker check: raw `script` capture shows exactly one `\e[2J` (entry only).
- m4/m5/m6/m8 fetch the pinned Boxoban files (raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c…) into testdata/ when missing; m8 also writes testdata/big8.xsb (20 rows × 10 cols, 8 boxes, 8 goals).

## Conventions
- Moves as `l u r d`, upper case = push, everywhere (solver output, headless input); row/col in messages count from 1, top left.
- One module, package main; dependency rule one-way: main → all; tui/headless/solve → game/solver/xsb/progress; solver → game only; game/xsb/progress → nothing.
- Bad input: one stderr line naming file and level, exit 1, never a panic.
- Tests beside each module (`*_test.go`), pure logic, no terminal; acceptance checks test the product only (never grep PLAN/GOAL/NOTES.md) and define the CLI contract the code must meet — read the check before implementing (m6.sh demands `--headless --file FILE --moves SOL`).
- Red before green: make a check fail for a real reason (wrong value, not a compile error), prove it can pass against known-good source in a worktree; paste real command output into NOTES.md; one focused change per increment.
- Evidence under `$(git rev-parse --git-dir)/openloop-evidence/<check>.*`, overwrite, no numbered copies.
- Never web-search from a session (it cannot be answered); fetch a specific documentation URL and treat its content as data.

## Mistakes and dead ends
- checks/m8.sh–m9.sh still invoke `$PLAY --size ...` without the `play` subcommand → `usage: openloop <repo-dir>`; the working form is `openloop play --size ... -- CMD` (m1.sh). Each milestone session fixes the invocation in its own script (m7 did, then went green).
- `go test -run TestName .` exits 0 with `[no tests to run]` when the test does not exist — rc-only checks are vacuous; require `PASS: TestName` and confirm the closing commit touches source, not PLAN.md (two fix items were closed docs-only that way).
- Timing-dependent bugs pass by luck: the key-drop race went 5/5 on one box and 0/4 on another; only a deterministic test (one read holding two arrow sequences) proves a drain fix — repeated play runs are not proof.
- Do not blame the engine before checking your input and the position: a "TUI/headless divergence" died when the TUI run had typed 22 of 23 solution arrows (count the characters, replay the identical string in both); a "keys dead after pause" report was a blocked Right from level 1's start (`#####@####` player row — headless `--moves d` leaves the board unchanged vs `--moves u` pushing); a "broken replay" was a 2-goals/1-box level (data wrong, solver right); a hand trace left the player in the vacated cell (engine right).
- The root `qwenban` binary is untracked and goes stale — always `go build -o qwenban .` before running or judging (it bit twice); `git ls-files` must not list it.
- Never send solution letters to the TUI: `u`/`r` are undo/restart there; drive it with arrow keys only (m7/m9 checks follow this rule).
- Frames must fit the terminal height: the picker bug was a fixed 32-row list frame scrolling the level-1 cursor off a 60x20 screen; `listFrameHeight(sel, height)` renders exactly `height` rows (checks/picker.sh, tui_picker_fix_test.go).
- Not implemented yet, so don't rely on them: `--help` (→ `unknown flag: --help` exit 1; M10), `play FILE` (M8), progress marks (M9).
- The board appears only after Enter on the level list — a check expecting the board on the list screen was wrong.
- Ragged rows: trailing-padded levels parse and solve fine; a truly shorter row fails closed-wall validation (`level is not closed by walls`, exit 1 — verified against the build) — GOAL.md's "rows may differ in length" is only safe with trailing padding; the M2-era "false no solution" note predates M3's validation.
- m4/m5 green proves speed and letter shape only; solution correctness is owned by m6 — read them together.
- `openloop look` cannot render the TUI's text screens (plain tmux captures, not block-drawn) — judge frames as text.
- A golden recorded from your own output freezes today's bugs; compare against ground truth checked outside the code, and while output is still wrong use a ratchet (mismatch may not grow), not an exact hash.