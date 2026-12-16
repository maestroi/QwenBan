# qwenban

Sokoban in a person's terminal over SSH: 100 puzzles from DeepMind's Boxoban
set built in, pushed box by box with the keyboard, with undo and restart, from
the first puzzle to the last. Go, standard library only (plus
`golang.org/x/term` for raw terminal mode).

## Install

Build from source with Go 1.27 or newer — these steps, followed in a fresh
clone, build and run:

    git clone https://github.com/maestroi/QwenBan.git
    cd QwenBan
    go build -o qwenban .

Once v0.1.0 is published, the linux/amd64 `qwenban` binary is on the
Releases page (download it, `chmod +x qwenban`), and
`go install github.com/maestroi/QwenBan@v0.1.0` works too.

The version the binary prints (run from that fresh clone):

    $ ./qwenban --version
    qwenban 0.1.0

## Run — the level list

    ./qwenban

opens the level list: levels 1–100, one selected (real screen, from the play
runs in `.git/openloop-evidence/`):

    qwenban - Sokoban, Boxoban levels 1-100

    >   1
        2
        ...
    up/down or w/s select  Enter play  q/Esc quit

Arrow keys (or W/S) move the selection, Enter starts the selected level,
`q` or Esc quits and leaves the terminal exactly as it was (cursor shown,
screen restored). Resizing the window redraws the list.

## Play a level

Enter on a level draws its 10×10 board with the standard Sokoban characters —
`#` wall, `@` player, `+` player on a goal, `$` box, `*` box on a goal,
`.` goal, space floor — over the status line and key hint (real screen, level 1):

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

    Level 1/100  moves 0  pushes 0
    arrows/WASD move  u undo  r restart  Esc list  q quit

| Key | Action |
| --- | --- |
| arrows or W A S D | move the player one square; walking into a box pushes it one square when the square behind it is floor or goal |
| `u` | undo the last move (a push is undone with the box), as often as you like — also after the level is solved |
| `r` | restart the level |
| Enter | when every box is on a goal: start the next level (after level 100, back to the list) |
| Esc | back to the level list |
| `q` | quit |

A move into a wall, or a push into a wall or another box, does nothing and
counts no move — pressing Down on level 1 (wall below the player) leaves the
screen byte-identical (`Level 1/100  moves 0  pushes 0`), while Up pushes the
box above: real screen after one Up press,

    Level 1/100  moves 1  pushes 1

with the board's top rows now `#####$$###` / `#####@ ###`. Resizing the window
mid-level redraws the board, counters kept.

## Solve, undo, restart

When every box is on a goal the status line reads (real screen, level 1
solved with the 23 arrow keys `↑↑↑↓↓↓→↑↑↑↑↓→↑↓←↑←←←↓→`, the Boxoban solution
`UUUUdddrUUUURdrUlULLLdR`):

    Solved in 23 moves, 15 pushes. Enter: next level

Enter starts the next level — real screen: `Level 2/100  moves 0  pushes 0`;
after level 100, Enter goes back to the list (real run: solved level 100 with
`rurrDrdLdDuuLUlDDlDldR` → `Solved in 22 moves, 9 pushes. Enter: next level` →
Enter → list, `> 100` selected). Undo works after the solved line too: real
screen after one `u` from solved,

    Level 1/100  moves 22  pushes 14

and `r` restarts the level at any time, solved or not.

## Start a level directly, version, bad input

    ./qwenban --level 7   # start level 7 directly (real run: --level 5 opens
                          # the level 5 board, `Level 5/100  moves 0  pushes 0`;
                          # Esc returns to the list on `>   5`)
    ./qwenban --version   # prints the version: qwenban 0.1.0

A level number outside 1–100, or an unknown flag, gives a one-line error and
exit code 1, never a panic (real outputs):

    $ ./qwenban --level 101; echo $?
    qwenban: level 101 out of range 1-100
    1
    $ ./qwenban --bogus; echo $?
    qwenban: unknown flag "--bogus"
    1

## Headless mode

For checks without a terminal — plays the moves on a level, prints the final
board and ends with `solved` or `not solved`, exit code 0. Moves are the
standard Sokoban letters `l u r d`, either case — upper case marks a push, as
solutions are usually written, but the game works out pushes itself. Real run:

    $ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
    ##########
    ###    * #
    ## *    *#
    ##   @*  #
    #####    #
    ####   ###
    #####  ###
    #####  ###
    ##### ####
    ##########
    solved

A letter that is no move gives a one-line error and exit code 1; a move that
is blocked does nothing, as in the game — real run:

    $ ./qwenban --headless --level 1 --moves l   # wall to the left: no move
    ...     # the board unchanged
    not solved
    $ ./qwenban --headless --level 1 --moves x; echo $?
    qwenban: bad move 'x': moves are l u r d (upper case = push)
    1

## Where the levels come from

Levels 1–100 are puzzles 0–99 of the **Boxoban** test set by DeepMind,
downloaded from the pinned commit in [REFERENCES.md](REFERENCES.md)
(`unfiltered/test/000.txt`) and embedded in the binary; the shipped levels
live in `levels/levels.txt`, and `scripts/check_levels.sh` re-downloads the
file and proves they are equal row for row (real run:

    $ ./scripts/check_levels.sh
    fetching https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt
    check_levels: OK — levels 1-100 equal Boxoban puzzles 0-99

Boxoban is Apache-2.0 licensed; its [LICENSE](levels/LICENSE) ships next to
the levels in `levels/`.

## Development

    ./verify.sh                       # gofmt, go vet, go build, go test (real run: verify: OK)
    go test ./...                     # rules, level data, headless mode
    ./scripts/check_levels.sh         # levels vs the pinned Boxoban file
    ./scripts/headless_check.sh ./qwenban  # headless acceptance checks (real run: headless_check: OK)

CI runs `./verify.sh` (gofmt, go vet, go build, go test) and the headless
checks on every push and pull request; pushing a `v*` tag builds the
linux/amd64 binary and publishes a GitHub Release with the CHANGELOG section
as notes (see `.github/workflows/`).
