# qwenban

A Sokoban game for your terminal: 100 puzzles from DeepMind's Boxoban set
built in, pushed box by box with the keyboard, with undo and restart, from
the first puzzle to the last.

## Install

Pick one.

### From the Releases page

Every `v*` tag publishes a `qwenban-linux-amd64` binary on the
[Releases page](https://github.com/maestroi/QwenBan/releases):

```sh
curl -L -o qwenban \
  https://github.com/maestroi/QwenBan/releases/latest/download/qwenban-linux-amd64
chmod +x qwenban
./qwenban
```

### Build from source

Needs Go 1.27 or newer (`go version` to check):

```sh
git clone https://github.com/maestroi/QwenBan.git
cd QwenBan
go build -o qwenban .
./qwenban
```

`go build -o qwenban .` at the repo root is the one build command; the
binary is never committed.

## Play

- `qwenban` opens the level list: levels 1–100, Up/Down or W/S move the
  selection, Enter opens the level, `q` or Esc quits and restores the
  terminal exactly as it was.
- In a level, arrows or W A S D move the player one square; walking into a
  box pushes it when the square behind it is free floor or goal.
- `u` undoes the last move (a push is undone with the box), `r` restarts
  the level; both keep working after the level is solved.
- The status line reads `Level N/100  moves M  pushes P`; with every box
  on a goal it reads `Solved in M moves, P pushes. Enter: next level`.
- `qwenban --level N` starts level N directly.

## Headless mode

Play without a terminal (for checks and scripts):

```sh
./qwenban --headless --level 1 --moves u
```

prints the final board and, as its last line, `solved` or `not solved`.
Moves are `l u r d` in either case (upper case = a push). A letter that is
no move, or a level outside 1–100, prints one error line and exits 1.

## Version

```sh
./qwenban --version
```

prints the version from the repo's `VERSION` file — the single version
source; the release tag is `v<version>`.

## Levels and licence

Levels 1–100 are puzzles 0–99 of `unfiltered/test/000.txt` from DeepMind's
Boxoban set at the pinned commit 78011d8 (URLs in REFERENCES.md). The
levels are Apache-2.0; their LICENSE ships beside `levels/000.txt` and is
named here.
