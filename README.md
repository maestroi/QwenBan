# qwenban

Sokoban in your terminal: 100 puzzles from DeepMind's Boxoban set, built
into the binary, pushed box by box with the keyboard, from the first
puzzle to the last — plus a solver, hints, your own level files and
progress that survives restarts. Go, standard library plus
`golang.org/x/term`.

## Install

### From a release (no Go needed)

Each `v*` tag publishes a GitHub Release with a linux x86_64 archive,
`qwenban-linux-amd64.tar.gz`, on the
[Releases](https://github.com/maestroi/QwenBan/releases) page:

```sh
tar -xzf qwenban-linux-amd64.tar.gz
./qwenban-linux-amd64 --version    # qwenban 0.2.0
```

### Build from source

Requires Go 1.27. From the repo root:

```sh
go build -o qwenban .
```

The binary is `./qwenban`; nothing else is needed — the levels are
embedded at build time.

## Play

```sh
./qwenban              # level list: 1-100
./qwenban --level 7    # start level 7 directly
./qwenban play FILE    # play the levels of your own level file
./qwenban solve FILE   # print a solution for the file's first level
./qwenban --version    # qwenban 0.2.0
```

On the list, `arrows` or `W`/`S` (also `A`/`D`) move the selection,
`Enter` starts the selected level, `q` or `Esc` quits and leaves the
terminal exactly as it was.

In a level the board is drawn with the standard Sokoban characters, one
cell per square: `#` wall, `@` player, `+` player on a goal, `$` box,
`*` box on a goal, `.` goal, space floor. The status line reads
`Level N/100  moves M  pushes P` with the key hints under it.

| key | action |
| --- | --- |
| arrows / W A S D | move one square; walking into a box pushes it when the square behind is free |
| `h` | hint: marks the box to push next on the board and names the push in the status line |
| `u` | undo the last move (a push is undone with the box), as often as there are moves |
| `r` | restart the level |
| `Esc` | back to the level list (from the list: quit) |
| `q` | quit |

`u` and `r` keep working after the level is solved. When every box is
on a goal the line reads `Solved in M moves, P pushes. Enter: next
level`; `Enter` starts the next level, and after level 100 returns to
the list. A move into a wall, or a push into a wall or another box,
does nothing and counts no move. Resizing the terminal redraws the
board in place (alternate screen, no scrolling).

A level number outside 1–100, or an unknown flag, prints a one-line
error and exits 1.

## Hints

While playing, `h` asks the built-in solver for the next push from the
current position: the board marks that box with `&` and the status line
names it, rows and columns counted from 1 at the top left:

```
hint: push the box at row 8, column 6 up
```

The hint works after moves of your own — even after a wrong push, as
long as the level can still be solved from there. A position that can
no longer be solved shows

```
no solution from here: u undo, r restart
```

Any move, undo or restart drops the mark.

## Solve

`qwenban solve FILE` reads the first level of a standard Sokoban level
file (`.xsb`, `.sok` or `.txt`) and prints a solution as one line of
`l u r d` letters, upper case where a box is pushed, exit 0; a level
with no solution prints `no solution` and exits 1. The solver is the
program's own search — A* over box pushes with dead-square pruning and
a min-cost box-to-goal matching — no external program: it solves the
first ten Boxoban `hard` puzzles in milliseconds each.

The solution replays through the game: on a built-in level with
`--headless --level N --moves <sol>`, on a file's level with
`--headless --file FILE --level N --moves <sol>`.

## Your own level files

`qwenban play levels.xsb` opens the level list for the levels in that
file, titled by the file name and numbered from 1; everything else
works as with the built-ins. A file holds one or more levels as rows of
`#` wall, `@` player, `+` player on goal, `$` box, `*` box on goal,
`.` goal and space floor, separated by blank lines or by lines that are
not board rows (titles, `;` comments — the Boxoban `; N` headers
included); rows may differ in length. A Boxoban file works the same
way, and so do `.sok` and `.txt` files.

A file with no level in it, a level that is not closed by walls, or one
whose boxes and goals differ in number gives a one-line error naming
the file and the level, and exits 1.

## Progress

The level list of a played file marks solved levels with `✓` and shows
the selection's best result (`best 63 moves`); the marks survive
quitting and starting again. Progress is kept per level file in
`$XDG_DATA_HOME/qwenban/` (default `~/.local/share/qwenban/`), one
small file per set. The built-in set keeps no marks.

## Headless mode

For checks without a terminal:

```sh
./qwenban --headless --level N --moves <moves>
```

plays the moves on level N and prints the level's rows with the
standard characters, and as the last line `solved` or `not solved`
(exit 0). Moves are the Sokoban letters `l u r d`, either case (upper
case marks a push, as solutions are usually written; the game works
pushes out itself). A blocked move does nothing, as in the game. A
letter that is no move gives a one-line error and exit 1.

Example — the solution of Boxoban puzzle 0 (level 1):

```sh
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

ends with `solved`.

## Levels and licence

Levels 1–100 are puzzles 0–99 of DeepMind's Boxoban
`unfiltered/test/000.txt`, pinned at commit
`78011d8c86ad423bfb2e1005012393b4c3c24409`:
<https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/unfiltered/test/000.txt>
Each puzzle is 10 rows of 10 characters with exactly four boxes and
four goals. The shipped copy is `internal/levels/boxoban.txt`, embedded
into the binary; `go test` diffs it row for row against the pinned file
(`internal/levels/testdata/000.txt`).

Boxoban is (c) Google DeepMind, licensed Apache-2.0. The licence text
ships next to the levels (`internal/levels/LICENSE`) and at the repo
root (`LICENSE`).

## Development

```sh
./verify.sh        # gofmt, go vet, go build, go test — prints "verify: OK"
go test ./...      # rules, level data, flags/headless
```

`CHECKS.md` lists one script per acceptance milestone; each exits 0
exactly when the milestone holds. CI (`.github/workflows/ci.yml`) runs
`./verify.sh` (gofmt, vet, build, test) with a cached Go build, then
the headless outcomes and the solver outcomes (a few puzzles of each
Boxoban set), on push and pull request. Pushing a `v*` tag
checks the tag against the version in `main.go`, builds the linux
amd64 binary and publishes a GitHub Release with that version's
CHANGELOG section as notes (`.github/workflows/release.yml`).

See `TRY-IT.md` for a numbered walkthrough with real output.