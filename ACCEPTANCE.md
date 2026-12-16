# ACCEPTANCE — qwenban: Go Sokoban TUI over SSH, Boxoban levels 1–100
Target: one Go 1.27 binary `qwenban` (stdlib + golang.org/x/term). GOAL.md names no local
files: its sources are Boxoban `unfiltered/test/000.txt`, its README, its Apache-2.0
LICENSE at pinned commit 78011d8c… (URLs in REFERENCES.md), none in the repo yet. No roms/,
reference images or test files on disk [known: ls shows only GOAL/REFERENCES/TOOLS/verify.sh/.gitignore/log];
test inputs are CLI args `--level N`, `--moves`, `--version`; local gate `./verify.sh` [known].
M1: Builds, version, bad input — `go build -o qwenban .` succeeds; `--version` prints a
version; `--level 0`, `--level 101`, unknown flag each: one error line, exit 1, no panic.
Check: `./verify.sh` → `verify.sh: OK`; `./qwenban --level 0; echo $?` → `1`.
M2: Levels match Boxoban — embedded levels 1–100 equal puzzles `; 0`–`; 99` of 000.txt row
for row (10×10, four `$`, four `.`); LICENSE ships beside levels, source named in README.
Check: `go test ./...` includes a fidelity test of all 100 levels vs the pinned file
(vendored copy works offline) and passes; LICENSE present next to the level data.
M3: Play a level in terminal (MVP) — list 1–100 (arrows/W/S select, Enter starts, q/Esc
quits leaving terminal as it was: cursor shown, screen restored); board drawn in place
(alternate screen, no scroll), one cell per square: `#` wall, `@` player, `+` player on
goal, `$` box, `*` box on goal, `.` goal, space floor; status `Level N/100  moves M
pushes P` + legend `arrows/WASD move  u undo  r restart  Esc list  q quit`; arrows/WASD
move one square, a box is pushed one square if the square behind it is floor or goal, a
move into wall or push into wall/box does nothing and counts no move; `u` undoes last move
(push undoes with box) as often as moves exist, `r` restarts, both after solved; solved
status `Solved in M moves, P pushes. Enter: next level`, Enter → next level (after 100 →
list); `--level N` starts directly. Check: `openloop play --size 100x40 -- ./qwenban <
script` expects list, then `Level 1/100  moves 0  pushes 0`, board = puzzle 0 (row 1
`##########`, row 9 `#####@####` [known: fetched]); arrow → `moves 1`, `u` → `moves 0`,
Esc → list, q → cursor visible; solved-line wording pending a known solution [unsure].
M4: Headless move playback — `--headless --level N --moves <moves>` (letters `l u r d`,
either case, upper = push, game counts pushes itself) prints final board rows with standard
chars, last line `solved`/`not solved`, exit 0; a letter that is no move → one error line,
exit 1; blocked move does nothing. Check: `./qwenban --headless --level 1 --moves u`
shows puzzle 0 with row 7 `#####$###`, row 8 `#####@ ###`, row 9 `##### ####` (box pushed
up; compare fetched 000.txt), last line `not solved`, exit 0; `--moves x` → exit 1.
M5: Resize, CI, release — resize while playing redraws board (check: play screen after
resize shows full board); Actions on push+PR: go build, go vet, `go test ./...`, empty
`gofmt -l`, headless on a few levels; `v*` tag builds linux amd64 + GitHub Release with
CHANGELOG section as notes; `--version` prints tag's version; ends at 0.1.0; README:
install, keys, headless, level source + licence. Check (local, pre-merge): workflow file
exists with those commands; build stamped v0.1.0 prints `0.1.0`; CHANGELOG.md has section.
Ground truth: 000.txt fetched [known] — 12000 lines, `; 0`…`; 999`, blank line between
puzzles, 10×10 grids; puzzle 0 = level 1 (`@` at row 9 col 6, 1-based); not in repo yet.
Boxoban README fetched [known]: 4 boxes + 4 goals per puzzle, unfiltered test = 1000.
LICENSE Apache-2.0 + wiki chars/rules/letters: REFERENCES.md URLs [known as claims, not
fetched]. No reference images anywhere [known]; published solutions [unsure].