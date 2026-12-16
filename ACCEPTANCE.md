# ACCEPTANCE.md — is the qwenban goal (solver, hints, file play, progress) really met?

## Target
- `qwenban`: this repo's Go terminal Sokoban game, v0.1.0 today — level list, board drawn with `# @ + $ * .` and spaces, arrows/WASD, undo/restart, headless `--level N --moves`. [known: main.go, README.md]
- The goal adds to that one binary: `solve file.xsb` (one line of `l u r d`, upper = push; or `no solution`, exit 1), an `h` hint key while playing, `play file.xsb`, progress in `$XDG_DATA_HOME/qwenban/`, one-line errors. [known: GOAL.md]
- Inputs in repo: `levels/boxoban000.txt` (100 built-in Boxoban puzzles, `; N` headers) [known: head, `grep -c "^; "` = 100]; `testdata/solutions.txt` (one committed solution per level). [known: head]
- External: Boxoban `unfiltered/test/000.txt` and `hard/000.txt`, pinned commit 78011d8…, URLs in REFERENCES.md; the hard set is NOT in the repo. [known: REFERENCES.md, find]
- To make: the Sokoban Wiki example `##### / #@$.# / #####` and a 20×10 level with eight boxes, as test files. [known: GOAL.md names them; not in repo]
- No ROMs or reference images anywhere; all ground truth is text. [known: find]

## Milestones — each adds one runnable thing on the one before
M1: Old game still passes — nothing regressed: build/vet/test/gofmt green, headless level 1 with the committed solution ends `solved`. Check: `sh verify.sh` → `verify: OK`; `./qwenban --headless --level 1 --moves "$(head -1 testdata/solutions.txt)" | tail -1` → `solved`.
M2: Solve one level file (MVP) — `qwenban solve` prints a winning line of move letters, or `no solution`. Check: `printf '#####\n#@$.#\n#####\n' > /tmp/one.xsb && ./qwenban solve /tmp/one.xsb; echo $?` → exactly `R` (lower-case `r` also correct) and 0 [from memory: that level needs one right push]; a sealed level → `no solution`, exit 1.
M3: Boxoban sets solve fast — first ten puzzles of each set, each written to its own `.xsb`, solved in seconds not minutes, and every printed solution replays to `solved`. Check: fetch both 000.txt files (REFERENCES.md URLs), split the first ten of each, `time ./qwenban solve pN.xsb` finishes in a few seconds each; replay each solution on its level → `solved`.
M4: Play any level file — `qwenban play file.xsb` opens a list titled by the file name, levels numbered from 1, played like the built-ins; a Boxoban `; N` file works the same. Check: interactive run (openloop play) on a two-level classic file: list shows the file title and `1`, `2`; Enter opens the board; solving shows `Solved in M moves, P pushes`.
M5: Progress survives restart — solved levels are marked `✓` with `best N moves` in the list, and the marks are still there after quitting and starting again; stored per level file under `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`). Check: solve a file's level, quit, `XDG_DATA_HOME=/tmp/xdg ./qwenban play file.xsb` → list shows `✓` / `best …`; a fresh XDG dir shows no marks.
M6: Hint key leads to win — `h` marks the box to push next on the board and the status line reads `hint: push the box at row R, column C <dir>` (1-based); after the player's own moves `h` still leads if solvable; a dead position says `no solution from here: u undo, r restart`. Check: on level 1 press `h` push by push along the committed solution; push a box into a corner, `h` → that message; `u` then `h` → a hint again.
M7: Bad files error cleanly — an empty file, a level not closed by walls, and boxes ≠ goals each give one line naming file and level, exit 1, never a panic. Check: `./qwenban solve` (and `play`) on empty file, open-border level, 1-box/2-goal level → each exits 1 with one line containing the file name, no `panic` in output.
M8: Version 0.2.0 proven — version, CHANGELOG and release workflow all say 0.2.0; README documents solve, hints, own level files, progress. Check: `go build -o qwenban . && ./qwenban --version` → `0.2.0`; CHANGELOG has a `## 0.2.0` section; `.github/workflows/release.yml` exists and builds linux/amd64 on `v*` tags (read it — never push).

## Ground truth outside the code
- `levels/boxoban000.txt` is the first 100 puzzles of the pinned `unfiltered/test/000.txt`; its puzzle 0 is the board README draws for level 1. [known: head]
- `testdata/solutions.txt`: line 1 is the level-1 solution that headless prints `solved` for (README shows that run). [known: head; README]
- Boxoban puzzles are 10×10 with four boxes and solvable; `hard` was filtered to be harder. [known: GOAL.md quotes the pinned README; the sets themselves are not in the repo]
- Level characters, `; N` headers and comments, solution letters `l u r d` (upper = push, lower still correct): Sokoban Wiki and Boxoban README pages listed in REFERENCES.md. [known: read]
- The Wiki example `#@$.#` needs one right push, so its solution is `R`. [from memory]
