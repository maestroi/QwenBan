# qwenban

Sokoban in your terminal: 100 puzzles from DeepMind's Boxoban set, built
into the binary, pushed box by box with the keyboard, from the first
puzzle to the last. Go, standard library plus `golang.org/x/term`.

## Install

### From a release (no Go needed)

Each `v*` tag publishes a GitHub Release with a linux x86_64 archive,
`qwenban-linux-amd64.tar.gz`, on the
[Releases](https://github.com/maestroi/QwenBan/releases) page:

```sh
tar -xzf qwenban-linux-amd64.tar.gz
./qwenban-linux-amd64 --version    # qwenban 0.1.0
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
./qwenban --version    # qwenban 0.1.0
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
the headless outcomes, on push and pull request. Pushing a `v*` tag
checks the tag against the version in `main.go`, builds the linux
amd64 binary and publishes a GitHub Release with that version's
CHANGELOG section as notes (`.github/workflows/release.yml`).

See `TRY-IT.md` for a numbered walkthrough with real output.