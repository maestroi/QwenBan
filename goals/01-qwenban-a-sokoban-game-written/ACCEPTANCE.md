# ACCEPTANCE.md — is the qwenban goal really met?

Target: `qwenban`, a Sokoban game in Go (Go 1.27, stdlib + golang.org/x/term only) played in a terminal over SSH [known: GOAL.md, TOOLS.md].
Levels: first 100 puzzles of google-deepmind/boxoban-levels `unfiltered/test/000.txt`, pinned commit
78011d8c86ad423bfb2e1005012393b4c3c24409, built into the binary; Apache-2.0 [known: GOAL.md, REFERENCES.md]. No ROMs, no reference images exist [known: ls].
Test input: that 000.txt — NOT committed yet (repo holds only docs, verify.sh, no Go sources) [known: find]; once committed with its
LICENSE it is the expected board for each level: puzzle N-1's 10 rows of 10 chars using `# @ $ .` [known: fetched the pinned URL —
`; 0` header then 10 rows; e.g. level 1's last inner row is `#####@####`]. Rules: a box is pushed only if the square behind it is
free; solved = every box on a goal; solution letters `u d l r`, upper case = push [known: GOAL.md; Sokoban Wiki page cited there, details from memory].

Milestones — each check runs locally before any merge; `openloop play` drives the TUI as a person would [known: TOOLS.md]:
M1: Version and bad-input errors — `go build -o qwenban .` at repo root; `./qwenban --version` prints a version; `./qwenban --level 5`
opens level 5 directly; `--level 0`, `--level 101`, unknown flag each print one error line and exit 1, never panic. Check:
`./qwenban --level 0; echo $?` → one error line, then `1`; `./qwenban --version` → one version line.
M2: Level list opens — `./qwenban` shows levels 1–100; arrow keys or W/S move the selection, Enter starts the selected level,
q/Esc quits leaving the terminal exactly as before (cursor shown, screen restored) [known: GOAL.md]; the list's exact look and
scroll behaviour are unspecified [unsure]. Check: `openloop play` — select level 2 with Down, press q, final screen equals pre-run screen.
M3: Play a real level (MVP) — board drawn 10x10, one cell per square, `#` wall `@` player `+` player-on-goal `$` box `*` box-on-goal
`.` goal space floor; status line `Level N/100  moves M  pushes P`; hint line `arrows/WASD move  u undo  r restart  Esc list  q quit`;
alternate screen, redrawn in place, default colours only [known: GOAL.md]; arrows/WASD move one square, walking into a box pushes it
iff the square behind is floor or goal, moves into walls and blocked pushes do nothing and count no move. Check: `openloop play` on
level 1 (exact board known: puzzle 0 above) — push a box: board changes, moves+1, pushes+1; walk into a wall: nothing changes.
M4: Undo restart solved flow — `u` undoes the last move (a push is undone with its box), as many times as moves were made, and keeps
working after solving; `r` restarts; when every box is on a goal the status says `Solved in M moves, P pushes. Enter: next level`;
Enter starts the next level, after 100 back to the list [known: GOAL.md]. Check: `openloop play` — move, `u` restores the prior board
and counter, `r` restores the start; the solved line appears on level 1 (no published solution for it in the repo [unsure] — find one
by playing, or use a headless-derived vector).
M5: Levels match Boxoban — 000.txt and its Apache-2.0 LICENSE committed beside the levels; level N's rows equal puzzle N-1's rows
exactly [known: GOAL.md success #2]; headless `./qwenban --headless --level N --moves lU` prints the final board rows then `solved`
or `not solved` as its last line, exit 0; upper or lower case both valid; a blocked move is a no-op; a letter that is no move gives
one error line and exit 1 [known: GOAL.md success #3]. Check: `./qwenban --headless --level 1 --moves ll` prints a board plus
`not solved`, exits 0, board rows match the committed file's puzzle 0; `--moves X` exits 1 with one error line.
M6: Terminal stays healthy — quitting from list or from a level leaves the terminal exactly as it was; a resize while playing redraws
the board [known: GOAL.md success #4]. Check: `openloop play` — resize mid-level, board re-renders whole; after q, screen and cursor
match the state before launch.
M7: CI, README, release — GitHub Actions on push and PR run `go build`, `go vet`, `go test ./...`, empty `gofmt -l`, and the headless
outcome on a few levels; a `v*`-tag workflow builds the linux/amd64 binary and publishes a GitHub Release whose notes are the
CHANGELOG section; README covers install, keys, headless mode, level source and licence; no binaries committed [known: GOAL.md].
Checks (all local, no push/tag/merge): `cat .github/workflows/*.yml` shows those steps; `./verify.sh` ends `verify: ok`; a local
`go build -o qwenban .` yields `./qwenban --version` printing `0.1.0`, the goal's final version [known: GOAL.md].
