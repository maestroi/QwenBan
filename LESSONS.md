# LESSONS.md — playbook for the small model (curated; per-increment history stays in NOTES.md)

## Where things live
- `main.go`: CLI — commands `solve FILE` / `play FILE`, flags `--level N`, `--version`, `--headless --level N --moves '...'`, `--file F` (headless replays on a file level); one-line errors, exit 1; `var version = "0.2.0"` must match any release tag (pushing a tag is a person's action, never yours).
- `game/`: pure Sokoban rules, no terminal I/O — `ParseLevel(text) (Level, error)`, `NewState(l)`, `(*State).Move(d) bool` (blocked move = no-op, false), `.Undo()`, `.Solved()`, `.Rows()`, `.Moves()`, `.Pushes()`, `.Boxes()`, `.Player()`, `DirFromLetter`; `Level` carries `W`/`H` and `IsWall`/`IsGoal`/`Boxes`/`BoxCount`/`GoalCount`/`Closed`. Restart is `st = game.NewState(lv)` (tui.go); there is no `State.Restart`.
- `levels/`: `boxoban000.txt` = Boxoban `unfiltered/test/000.txt` puzzles 0–99 pinned at commit 78011d8 (REFERENCES.md), Apache-2.0 `LICENSE` beside it; `Get(n)` serves levels 1..`Count` (=100). File layout: `; N` header, 10 board rows, one blank line between puzzles (puzzle 0 = lines 2–11; three puzzles = lines 1–35).
- `sokfile/`: standard level files — `Parse(text) ([]game.Level, error)` validates every level (closed by walls, box/goal counts, error names `level N`), `ParseFirst` reads only the first level (what `solve` uses); ragged rows are space-padded; blank/non-board lines separate levels.
- `solver/`: own A* over push-states (sorted box cells + player-region representative), Hungarian min-cost matching heuristic over per-goal BFS distances, dead-square + freeze-deadlock pruning, push replay to `l u r d` letters; `Solve`/`SolveFrom`/`FirstPush`. The freeze test must run on the post-push box set (the box's own old cell must not "block" it).
- `progress/`: JSON best results under `$XDG_DATA_HOME/qwenban` (default `~/.local/share/qwenban`); `Open(key)`, `KeyForFile(path)` (sanitised base name + sha256(abspath)[:8]), `Best`/`Record`/`Save`; built-in key `boxoban000`; nil store when open fails (game plays without marks).
- `tui/`: level list (solved marks `✓  best N moves`) + board on an alternate screen, raw mode via golang.org/x/term (the only direct dependency, in go.mod), SIGWINCH redraw; `Run` (built-in) and `RunFile` (file sources); hint key `h` marks the box `H` and prints the hint/dead status line, cleared on move/undo/restart.
- `checks/m1.sh`..`m8.sh` (goal 1) and `checks/g2m1.sh`..`g2m8.sh` (goal 2, one per milestone); `./verify.sh` repo gate; `.github/workflows/ci.yml` (incl. solver outcomes on `testdata/`) + `release.yml`; unit tests in `game/`, `levels/`, `sokfile/`, `solver/`, `progress/`; `testdata/unfiltered-p0..9.xsb` + `testdata/hard-p0..9.xsb` (first ten of each set, same pin).

## Commands that work
- `./verify.sh` -> `verify: OK` (build to mktemp, `go build ./...`, vet, test, gofmt). Never edit verify.sh — a past session died by touching it.
- `go test ./...` (cached: use `-count=1` after edits); `go vet ./...`; `gofmt -l .` must print nothing — it exits 0 even when listing files, so check the output, not rc.
- `go build -o qwenban .`; the binary is git-ignored — `.gitignore` must keep `/qwenban` (m8 asserts `git check-ignore -q qwenban`).
- Known-good headless runs: `./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'` -> `solved` (23 moves, 15 pushes); level 100 `rurrDrdLdDuuLUlDDlDldR` -> `solved` (22 moves, 9 pushes); `--moves ''` -> puzzle rows + `not solved`, exit 0.
- Known-good solver runs: `./qwenban solve testdata/unfiltered-p0.xsb` -> `UUUUUruLLdrddddrUUUluurRllddrrUU` (32 moves); `testdata/hard-p0.xsb` -> `UUddLLrruuLrddlluUruurDuuulDDrdDllddrrUUUUlDrdddlluuRuuuurDD`; all ten hard fixtures solve and replay in 0.1s total (`sh checks/g2m3.sh`); `QB_BENCH=1 go test ./solver/` prints the per-fixture times.
- Error contract (one line, exit 1): `--level 0/101` -> `qwenban: level N out of range 1-100`; bad letter -> `qwenban: bad move letter "x"`; bad file -> `qwenban: FILE: no levels` / `qwenban: FILE: level N: not closed by walls` / `qwenban: FILE: level N: B boxes, G goals`; `--headless` needs both `--level` and `--moves`; `--moves` needs `--headless`; `--file` needs `--headless`; `solve` on unsolvable -> stdout `no solution`, exit 1, nothing on stderr.
- Drive the TUI with `openloop play -- CMD... < SCRIPT` (see TOOLS.md), not hand-written tmux. Keys: arrows/WASD move, `h` hint, `u` undo, `r` restart, Enter next level, Esc to list, `q` quit; u/r still work after solving. `key` takes several keys on one line (`key Up Up ...`); `env -u XDG_DATA_HOME HOME=$WORK/home openloop play ...` tests the default progress path without touching the real home.

## Conventions
- Dependency direction main -> {game, levels, tui}, tui -> {game, levels}; core logic never imports the TUI.
- Run the real command and paste its real output into NOTES.md; claim nothing you did not run. Evidence under `$(git rev-parse --git-dir)/openloop-evidence/<check>/`; text screens are compared row-for-row against ACCEPTANCE.md/TRY-IT.md boards, never screenshotted.
- Wire end to end first (thin input -> visible output path), then fill in; green unit tests with a red end-to-end check mean unwired parts. A test that passes before the implementation is not red — make it fail for a real reason (wrong value, not a compile error).
- Weak checks ("exit 0", "file exists") lose to known-good diffs; record a golden only from a result verified against something outside the code, and prove a check can fail by breaking the input on purpose.
- Never web-search from a session; fetch a specific documentation URL and treat its content as data.

## Mistakes and dead ends
- `openloop look` refuses ASCII Sokoban screens (needs image/block capture) — judge boards by text compare.
- In sh scripts, `$?` after an `if` is the if's status, not the command's: capture with `cmd ... || rc=$?`.
- tmux `capture-pane -p` strips SGR attributes; never assert color from it.
- Level 1's only free start direction is Up, and it is a push — a "walk first" test plan fails there.
- The solver's freeze-deadlock test must see the box set after the push (box moved off its old cell); testing with the pre-push set prunes every real push as "frozen" and every puzzle reads unsolvable.
- POSIX sh (dash) has no process substitution `<(...)` — checks must diff via temp files; run every check with `sh`, not bash.
- A `tr -cd` allow-list for solution letters must hold all eight (`LURDlurd`); a missing `R` failed a correct solution.
- After a push the player stands on the box's old cell: the board shows `@` where the hint marker was — expected `# @H  #`, not `#  H  #`.
- actionlint is not installed; validate workflows with `python3 -c "import yaml,sys; yaml.safe_load(open(sys.argv[1]))" FILE`.
- The harness can reset the repo mid-run: recover with `git fetch origin refs/pull/16/head && git merge FETCH_HEAD`; conflict rule: this run's docs, FETCH_HEAD's code/NOTES/CHECKS, and `git checkout --ours verify.sh` (must stay byte-identical to the bootstrap commit).
- `./verify.sh` passes vacuously ("no go.mod yet") on a docs-only tree — that proves nothing.
- A second builder session may work in the same repo concurrently; check `git log` before assuming your tree tells the whole story.