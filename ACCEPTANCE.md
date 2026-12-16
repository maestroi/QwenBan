# ACCEPTANCE.md — is the qwenban goal really met?

## Target
- `qwenban`: one Go program, a terminal Sokoban game over SSH (not a ROM/emulator). Repo today: no Go code, no go.mod (ls); go1.27.0 installed (go version). [known]
- Only external input: DeepMind Boxoban `unfiltered/test/000.txt`, pinned commit 78011d8… (REFERENCES.md) — 1000 puzzles of 10x10, four boxes/goals each; the game builds in puzzles 0–99 as levels 1–100. Apache-2.0. [known: fetched pinned URL — 12000 lines; puzzle 0 = 10 rows starting `##########` / `###    . #`]
- No ROMs, reference images or other test files exist in the repo. Ground truth is text (level grids, move letters).

## Milestones — each adds one runnable thing on the one before
M1: Builds and prints version — `go build -o qwenban .` succeeds; `./qwenban --version` prints one version line. Check: `./qwenban --version` prints e.g. `0.1.0`, exit 0.
M2: Levels match Boxoban — 100 levels built in; level N is puzzle N-1 of pinned 000.txt, row for row. Check: `go test ./...` passes with a test diffing all 100 boards against 000.txt from the pinned URL.
M3: Headless plays and reports — `./qwenban --headless --level N --moves <l,u,r,d letters, upper=push>` prints the level rows then `solved` or `not solved`, exit 0; blocked moves do nothing. Check: `./qwenban --headless --level 1 --moves X` → one error line, exit 1; with a committed solution string, last line `solved`, exit 0.
M4: Playable from the list (MVP) — `qwenban` shows level list 1–100; arrows/W-S select, Enter starts; board draws `#` walls, `@` player, `$` boxes, `.` goals on spaces, status line `Level 1/100  moves 0  pushes 0`; [from memory: plain monochrome text on an alternate screen] Check: `openloop play -- qwenban < SCRIPT` expects list text, Enter, level-1 board matching puzzle 0, one arrow moves the player one cell, `u` undoes, `r` restarts.
M5: Solve and advance — every box on a goal shows `Solved in M moves, P pushes. Enter: next level`; Enter starts next level (after 100, back to list); undo/restart still work after solving. Check: play script types the level-1 solution (same test vector as M3), sees the solved line, presses Enter, sees level-2 board.
M6: Bad inputs give small errors — `--level 0`, `--level 101`, unknown flag, non-move letter: one error line, exit 1, never a panic. Check: each of those commands exits 1 with exactly one line; headless blocked move leaves the board and counters unchanged.
M7: Terminal stays respected — quit (list or level) restores the terminal as it was (screen, cursor visible); resizing while playing redraws the board. Check: openloop play: `q` then capture shows a normal screen with cursor; resize mid-level, board redraws.
M8: CI and release proven — `.github/workflows` runs go build, go vet, go test, empty `gofmt -l`, headless checks on a few levels; a `v*` tag builds linux/amd64 and publishes a Release with the CHANGELOG section; `--version` prints the tag's version; LICENSE shipped next to levels; README covers install, keys, headless, level source+licence. Check (local, no push): workflow files exist; `git checkout v0.1.0 && go build -o qwenban . && ./qwenban --version` prints `0.1.0`.

## Ground truth outside the code
- Pinned 000.txt (REFERENCES.md URL) is the level source; comparisons are text diffs of the drawn board vs the file's rows. [known]
- Sokoban characters and `l u r d` push-letters come from the Sokoban Wiki page in REFERENCES.md. [known: read]
- Published Boxoban solution files [unsure: not verified]; otherwise solutions are search-generated and committed as test vectors, proven by M3 printing `solved`.
- Repo gate `./verify.sh` (build+vet+test+gofmt) passes trivially until go.mod exists. [known]
