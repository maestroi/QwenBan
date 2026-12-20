# ACCEPTANCE

## What the target is
- `qwenban`: a Go terminal Sokoban game played over SSH, built with `go build -o qwenban .` [known: repo empty — no .go files, no go.mod; ls].
- No ROMs/emulator here; the data input is DeepMind's Boxoban `unfiltered/test/000.txt` at pinned commit 78011d8c86ad423bfb2e1005012393b4c3c24409: puzzles 0–99 become levels 1–100, each puzzle 10 rows × 10 chars with exactly four `$` boxes and four `.` goals, one puzzle per `; N` header [known: cited in REFERENCES.md; file NOT yet in repo — ls/find found no .txt].
- Spec sources: Sokoban Wiki (level chars `# @ + $ * .` space; solution letters `u d l r`, upper case = push) and Boxoban README [known: URLs in REFERENCES.md, not fetched].
- No reference images exist anywhere in the repo [known: ls].

## Milestones
M1: Builds, version, errors (no UI) — `go build -o qwenban .` succeeds; `./qwenban --version` prints a version; `./qwenban --level 0`, `--level 101`, and an unknown flag each print a one-line error and exit 1, never a panic — check: each command plus `echo $?` is 1/0.
M2: Levels match Boxoban — 100 levels built into the binary; level N equals puzzle N-1 of `unfiltered/test/000.txt` at the pinned commit, row for row, 10×10, four `$`/four `.` each; Apache-2.0 LICENSE shipped next to the levels and source named in README — check: fetch the pinned URL, compare each puzzle's rows against the game's level rows (script in tests); `diff` LICENSE against the pinned LICENSE URL.
M3: Headless play works (MVP) — `./qwenban --headless --level N --moves <lurd letters>` prints the level's rows with standard chars and a last line `solved`/`not solved`, exit 0; lower case = same move, upper case = push; a blocked move does nothing; a non-move letter gives a one-line error, exit 1 — check: `--headless --level 1 --moves` empty/`ll` prints board = level 1 rows; one bad letter → exit 1; solve detection proven by a test with a recorded solution.
M4: Level list shows and quits — running `qwenban` opens a list of levels 1–100; arrows/W/S move the selection, Enter starts it, `q`/Esc quits leaving the terminal exactly as it was (cursor visible, screen restored); screen uses the alternate screen, redraw in place [appearance beyond GOAL.md: from memory] — check: `openloop play` types Enter then `q`, verifies list text and clean exit.
M5: Board draws, moves push — in a level: one cell per square with `# @ + $ * .` space; status line `Level N/100  moves M  pushes P` plus the key line `arrows/WASD move  u undo  r restart  Esc list  q quit`; arrows/WASD move one square, walking into a box pushes it when the square behind is floor/goal, walls and other boxes block with no move counted; a resize redraws [layout beyond GOAL.md: from memory] — check: `openloop play` enters level 1, sends a move, reads back status line and characters.
M6: Undo and restart — `u` undoes the last move (a push undoes the box too) as many times as moves were made; `r` restarts; both keep working after solved — check: `openloop play`: move, `u`, screen equals pre-move screen; `r` resets counters to 0.
M7: Solved flow chains levels — when every box is on a goal the status line says `Solved in M moves, P pushes. Enter: next level`; Enter starts the next level, after 100 it returns to the list; `--level N` starts N directly — check: a `go test` with a scripted solution reaches the solved line with matching counters; `openloop play` presses Enter and sees level 2's list/board.
M8: CI, release, README — a GitHub Actions workflow on push/PR runs `go build`, `go vet`, `go test ./...`, empty `gofmt -l` and headless checks; a `v*`-tag workflow builds the linux/amd64 binary and publishes a Release with the CHANGELOG section as notes; README documents install, keys, headless, level source and licence — check (no merge needed): workflow files exist, and a local build carrying version 0.1.0 makes `./qwenban --version` print `0.1.0`.

## Ground truth outside the code
- `unfiltered/test/000.txt` at the pinned commit (URL in REFERENCES.md) — authoritative levels; must be fetched to compare (not yet local).
- `LICENSE` at the same pinned commit — Apache-2.0, to ship next to levels [known: REFERENCES.md].
- Sokoban Wiki level format page — chars and solution-letter rules [known: REFERENCES.md].
- No known solution for level 1 and no reference screenshots exist [unsure] — solve checks must come from recorded/test solutions, not assumed frames.
