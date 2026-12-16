# qwenban

Sokoban for the terminal: 100 puzzles from DeepMind's Boxoban set built into the binary, pushed box by box with the keyboard over SSH. It also solves levels (`qwenban solve`), hints the next push (`h`), plays your own level files (`qwenban play FILE`) and keeps your progress between sessions. Go, standard library plus `golang.org/x/term`.

## Install

Pick one.

**From a release** (linux x86_64): download the `qwenban-linux-amd64` binary from the [Releases page](https://github.com/maestroi/QwenBan/releases), make it executable and run it:

```sh
chmod +x qwenban-linux-amd64
./qwenban-linux-amd64
```

**From source**, with Go 1.27, from the repository root:

```sh
go build -o qwenban .
```

That is the whole install either way: the levels are embedded in the binary. No other programs, ROMs or input files.

## Play

```sh
./qwenban
```

The level list opens: levels 1 to 100, 15 on screen at a time, with a `Levels lo–hi of 100` header that tracks the visible window as the list scrolls, so you always know where you are in the 100. Arrow keys (or W/S) move the selection, Enter starts the selected level, `q` or Esc quits and leaves the terminal as it was (cursor shown, screen restored).

In a level the board is drawn with the standard Sokoban characters, one cell per square: `#` wall, `@` player, `+` player on a goal, `$` box, `*` box on a goal, `.` goal, space floor. The status line shows `Level N/100  moves M  pushes P`.

Keys in a level (the screen's legend reads `arrows/WASD move  h hint  u undo  r restart  Esc list  q quit`):

| keys | action |
| --- | --- |
| arrows or W A S D | move one square; walking into a box pushes it when the square behind it is floor or goal; a move into a wall, or a push into a wall or another box, does nothing |
| h | hint: the board marks the box to push next and the status line names the push (see below) |
| u | undo the last move, a push undone with the box |
| r | restart the level |
| Esc | back to the level list |
| q | quit |

Undo and restart keep working after the level is solved. When every box is on a goal the status line says `Solved in M moves, P pushes. Enter: next level`; Enter starts the next level (after level 100, back to the list). The screen is an alternate screen, redrawn in place; a resize redraws the board.

## Hints

Press `h` while playing. The solver works out the position you are in now — also after you made moves of your own — marks the box to push next on the board (in reverse video) and prints the push in the status line:

```
hint: push the box at row 8, column 6 up
```

Rows and columns count from 1, top left. A wrong push does not lose you: press `h` again and the next push of a solution is named, as long as the position can still be solved. When no solution is left — a box pushed into a dead corner — the status line says:

```
no solution from here: u undo, r restart
```

Any move, undo, restart or level change clears the hint.

## Your own level files

```sh
./qwenban play levels.xsb
```

opens the level list for the levels of that file — titled by the file name, numbered from 1 — and plays them like the built-in ones. Standard Sokoban files work: `.xsb`, `.sok` and `.txt` hold one or more levels as rows of `#` wall, `@` player, `+` player on goal, `$` box, `*` box on goal, `.` goal and space floor; levels are separated by blank lines or by lines that are not board rows (titles, `;` comments). Boxoban files (`; N` headers) work the same way. Rows may differ in length; they are padded to the widest row of their level.

A file with no level in it, a level that is not closed by walls, or one whose number of boxes and goals differ gives a one-line error naming the file and the level, and exit code 1 — never a panic:

```
qwenban: levels.xsb: level 2 has 1 boxes and 2 goals
```

## Solver

```sh
./qwenban solve levels.xsb
```

reads the file's first level and prints a solution as one line of the Sokoban letters `l u r d`, upper case where a box is pushed, exit code 0. If the position has no solution it prints `no solution` and exits 1:

```sh
$ printf '#####\n#@$.#\n#####\n' > t.xsb
$ ./qwenban solve t.xsb
R
$ ./qwenban --headless --file t.xsb --level 1 --moves R
#####
# @*#
#####
solved
```

The solver is the program's own code — a push-based A* search over box configurations with dead-square pruning and a minimum-cost box-to-goal matching heuristic; no external solver programs or libraries. Hard Boxoban puzzles (the `hard` set) are solved in seconds, not minutes. Solutions are not required to be move-optimal.

## Progress

The game keeps your progress between sessions: the level list marks each solved level with `✓` and its best result, and the data survives quitting and starting `qwenban` again:

```
>   1 ✓ best 63 moves
```

Progress lives in `$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), one file per level source — the built-in levels and each played file keep their own marks. The best result is the fewest moves a solve of that level took; a worse solve does not lower it.

## Flags

- `--level N` — start level N (1–100) directly
- `--version` — print the version
- `--help`, `-h` — print a one-screen usage (keys, flags, level range) and exit 0
- `--headless` — play without a terminal: with `--level N --moves <moves>` print the final board (the level's rows with the standard characters), last line `solved` or `not solved`, exit 0
- `--moves <moves>` — Sokoban solution letters `l u r d`, either case (upper case = a push, as solutions are usually written; the game works out pushes itself); a blocked move does nothing, as in the game
- `--file F` — the level file for `--headless`: play level N of F instead of a built-in level

A level number outside 1–100, or an unknown flag, gives a one-line error and exit code 1, never a panic.

```sh
./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
```

prints the solved board for level 1 and ends on `solved`.

## Where the levels come from

The 100 built-in levels are the first 100 puzzles of DeepMind's Boxoban set, `unfiltered/test/000.txt` at commit `78011d8c86ad423bfb2e1005012393b4c3c24409` (the pinned URL is in REFERENCES.md), embedded as `internal/levels/levels.txt`; level N is puzzle N-1 of that file. Boxoban is from Google DeepMind and is Apache-2.0 licensed; the license ships next to the levels at `internal/levels/LICENSE`.

## Development

- `./verify.sh` — the gate: gofmt, go vet, go build, go test.
- `go test ./...` — headless-only tests (no terminal needed).
- `sh checks/m1.sh` … `sh checks/m6.sh`, `sh checks/s-m1.sh` … `sh checks/s-m6.sh` — one proof per ACCEPTANCE.md milestone, listed in CHECKS.md.
- CI runs on push and pull request (`.github/workflows/ci.yml`: `./verify.sh`, headless level checks and the solver on a few puzzles of each Boxoban set, build cached); pushing a `v*` tag checks it matches the version in `main.go`, builds the linux amd64 binary and publishes a GitHub Release with the CHANGELOG section as notes (`.github/workflows/release.yml`).