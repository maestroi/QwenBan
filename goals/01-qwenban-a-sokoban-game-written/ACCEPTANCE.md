# ACCEPTANCE — qwenban (Go Sokoban, 100 Boxoban levels)

Target: `qwenban` = Go terminal Sokoban played over SSH, 100 built-in puzzles (Go 1.27, stdlib + optional `golang.org/x/term`, `go build -o qwenban .` at repo root). `unfiltered/test/000.txt` = DeepMind's Boxoban test set (github.com/google-deepmind/boxoban-levels, pinned commit 78011d8, URL in REFERENCES.md, Apache-2.0): 1000 puzzles, puzzles 0–99 ship as levels 1–100. Sokoban Wiki = the rules source (characters `# @ + $ * .` space; move letters `u d l r`, upper case = push), an external doc cited in REFERENCES.md. The repo holds no code, no roms/, no test inputs and no reference images yet — docs only.

Puzzle 0 frame = level 1's board, fetched from the pinned URL 2026-12-17 [known] — compare screens against it:

```
##########
###    . #
## .   $.#
##    .$ #
#####    #
####   ###
##### $###
#####$ ###
#####@####
##########
```

M1: Play level 1 (MVP) — `go build -o qwenban .` gives `./qwenban`; it opens a level list (levels 1–100; arrows/W-S move selection, Enter starts, `q`/Esc quits and restores the terminal exactly: cursor shown, screen as before). A level draws in place (alternate screen, no scrolling) the 10×10 board with the characters above (`#` wall, `@` player, `$` box, `.` goal, space floor, `+`/`*` on goal), plus status line `Level N/100  moves M  pushes P` and hint line `arrows/WASD move  u undo  r restart  Esc list  q quit`. Arrows/WASD move one square; a box is pushed one square if the square behind it is floor or goal; a move into a wall, or a push into a wall or box, does nothing and counts no move. When every box is on a goal the status says `Solved in M moves, P pushes. Enter: next level`; Enter starts the next level (after 100, back to the list). Check: an `openloop play --size 100x40 -- ./qwenban < SCRIPT` session (Enter on level 1, then one Up press): screen shows the puzzle-0 frame with the box at row 7 moved to row 6, `@` one row up, status `moves 1  pushes 1` (deduced from the frame [known]).

M2: Levels are Boxoban — level N's 10 rows equal puzzles N-1 of the pinned 000.txt, row for row. Check: a script fetches the pinned URL, splits blocks on `; N`, diffs the built-in 100 levels against puzzles 0–99; diff output empty.

M3: Undo and restart — `u` undoes the last move (a push is undone with the box), as many times as there are moves; `r` restarts the level; both still work after the level is solved. Check: scripted play then `u`: board and counters return to the previous state each press; `r`: initial board, `moves 0  pushes 0`.

M4: Headless play — `qwenban --headless --level N --moves <moves>` plays the letters `l u r d` (either case; upper case = a push, marking is informational since the game works out pushes itself; a blocked move does nothing), prints the level's rows with the standard characters, and as last line `solved` or `not solved`, exit 0. A letter that is no move: one-line error, exit 1. Check: `./qwenban --headless --level 1 --moves U` prints the M1 Up-frame and `not solved`, exit 0; `--moves X` exits 1 with one line.

M5: Flags and errors — `qwenban --level N` starts level N directly; `--version` prints the version. A level number outside 1–100, or an unknown flag, gives a one-line error and exit code 1, never a panic. Check: `./qwenban --version` prints `0.1.0`; `./qwenban --level 0; echo $?` → 1; same for `--level 101` and `--bogus`; none of the outputs contains `panic`.

M6: Terminal manners — quitting from the list or from a level leaves the terminal exactly as it was; a terminal resized while playing redraws the board. Check: an `openloop play` session ending with `q`, screen capture afterwards equals the pre-run screen; a resize step mid-game leaves the full board drawn (whether `openloop play` has a resize step: [unsure]).

M7: Repo gates and release proof — CI on push and PR (GitHub Actions) runs `go build`, `go vet`, `go test ./...`, `gofmt -l` empty, and the headless outcome on a few levels. README: install, keys, headless mode, level source and licence; Apache-2.0 LICENSE shipped next to the levels. Never commit build output/binaries. The release itself (v* tag, GitHub Release with CHANGELOG notes) is done by a person — prove locally only. Check: a workflow file exists under `.github/workflows/` listing those steps; `gofmt -l .` empty; `./verify.sh` prints `verify: OK`; `go build -o /tmp/q . && /tmp/q --version` prints `0.1.0`.

Ground truth outside the code:
- Boxoban 000.txt @ pinned commit: verified by curl [known] — blocks start with `; 0`, `; 1`, … each a 10-row × 10-char grid of `#`, `.`, `$`, `@`, space, separated by a blank line; puzzle 0 has exactly four `$` and four `.`; puzzle 0 frame above. LICENSE URL returns HTTP 200 [known]. The file holds no solutions; `solved`/`not solved` outcomes must come from playing.
- Sokoban characters, solution letters and the solved rule: documented in REFERENCES.md (Sokoban Wiki) [known as a repo doc]; the live Wiki itself not re-checked [from memory].
- Screen layout beyond GOAL.md's literal strings (list appearance, exact status placement): [from memory]; only GOAL.md's quoted strings are normative.
