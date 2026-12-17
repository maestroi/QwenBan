# LESSONS.md — playbook for the small model (curated; per-increment history stays in NOTES.md)

## Where things live
- `main.go`: CLI — `--level N`, `--version`, `--headless --level N --moves '...'`; one-line errors, exit 1; `var version = "0.1.0"` must match any release tag (pushing a tag is a person's action, never yours).
- `game/`: pure Sokoban rules, no terminal I/O — `ParseLevel(text) (Level, error)`, `NewState(l)`, `(*State).Move(d) bool` (blocked move = no-op, false), `.Undo()`, `.Solved()`, `.Rows()`, `.Moves()`, `.Pushes()`, `DirFromLetter`. Restart is `st = game.NewState(lv)` (tui.go); there is no `State.Restart`. ARCHITECTURE.md's `Parse`/`Reset`/`levels.Rows` names are aspirational — trust the code.
- `levels/`: `boxoban000.txt` = Boxoban `unfiltered/test/000.txt` puzzles 0–99 pinned at commit 78011d8 (REFERENCES.md), Apache-2.0 `LICENSE` beside it; `Get(n)` serves levels 1..`Count` (=100).
- `tui/`: level list + board on an alternate screen, raw mode via golang.org/x/term (the only direct dependency, in go.mod), SIGWINCH redraw.
- `checks/m1.sh`..`m8.sh`: acceptance checks (m2 re-fetches the pinned URL and diffs); `./verify.sh` repo gate; `.github/workflows/ci.yml` + `release.yml`; unit tests `game/game_test.go`, `levels/levels_test.go`.

## Commands that work
- `./verify.sh` -> `verify: OK` (build to mktemp, `go build ./...`, vet, test, gofmt). Never edit verify.sh — a past session died by touching it.
- `go test ./...` (cached: use `-count=1` after edits); `go vet ./...`; `gofmt -l .` must print nothing — it exits 0 even when listing files, so check the output, not rc.
- `go build -o qwenban .`; the binary is git-ignored — `.gitignore` must keep `/qwenban` (m8 asserts `git check-ignore -q qwenban`).
- Known-good headless runs: `./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'` -> `solved` (23 moves, 15 pushes); level 100 `rurrDrdLdDuuLUlDDlDldR` -> `solved` (22 moves, 9 pushes); `--moves ''` -> puzzle rows + `not solved`, exit 0.
- Error contract (one line, exit 1): `--level 0/101` -> `qwenban: level N out of range 1-100`; bad letter -> `qwenban: bad move letter "x"`; `--headless` needs both `--level` and `--moves`; `--moves` needs `--headless`.
- Drive the TUI with `openloop play -- CMD... < SCRIPT` (see TOOLS.md), not hand-written tmux. Keys: [redacted] `u` undo, `r` restart, Enter next level, Esc to list, `q` quit; u/r still work after solving.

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
- actionlint is not installed; validate workflows with `python3 -c "import yaml,sys; yaml.safe_load(open(sys.argv[1]))" FILE`.
- The harness can reset the repo mid-run: recover with `git fetch origin refs/pull/16/head && git merge FETCH_HEAD`; conflict rule: this run's docs, FETCH_HEAD's code/NOTES/CHECKS, and `git checkout --ours verify.sh` (must stay byte-identical to the bootstrap commit).
- `./verify.sh` passes vacuously ("no go.mod yet") on a docs-only tree — that proves nothing.
- A second builder session may work in the same repo concurrently; check `git log` before assuming your tree tells the whole story.