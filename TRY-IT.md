# TRY-IT — check the qwenban 0.2.0 goal yourself

Every command below was run on this tree; the quoted output is the real
output. The steps follow what the checks in `checks/` (m1–m8, see
CHECKS.md) and the blind first-play session (screens 01–19 in
`.git/openloop-evidence/ux/1216-1043-First-play-a-fresh-tester/`) actually
ran, and cover every outcome in GOAL.md's "Success looks like": nothing
broken, the solver works on both Boxoban sets, `h` leads to the win, and
your own level files play with progress kept. Where a step is a screen a
person sees, the matching capture is named.

## What to install / build

- Go 1.27 (`go version` → `go1.27.0 linux/amd64`). tmux is needed only for
  the automated terminal checks (they use `openloop play`).
- Build at the repo root:

  ```sh
  go build -o qwenban .
  ```

  No output means success. (Or download `qwenban-linux-amd64` from the
  v0.2.0 release, `chmod +x` it, and use it in place of `./qwenban`.)

## 1. It builds, prints 0.2.0, and the old game still works (Success looks like 1)

```sh
./qwenban --version; echo $?
```

```
0.2.0
0
```

Play level 1: `./qwenban` opens the list (`qwenban — Boxoban levels`,
levels 1–100), `Enter` opens level 1, the board of Boxoban puzzle 0:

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

Level 1/100  moves 0  pushes 0
arrows/WASD move  h hint  u undo  r restart  Esc list  q quit
```

`Up` pushes the box below the player (`#####$$###` / `#####@ ###`,
`Level 1/100  moves 1  pushes 1`); `u` undoes, `r` restarts, `Esc` returns
to the list, `q` quits and restores the terminal — all as in 0.1.0.
Matches: the level-1 solved line is
`.git/openloop-evidence/ux/1216-1043-First-play-a-fresh-tester/11-solved.txt`
(`Solved in 23 moves, 15 pushes. Enter: next level`); the same undo state
(`moves 0  pushes 0`) is `06-undo.txt` on the tester's level 3.
Headless still works:

```sh
./qwenban --headless --level 1 --moves "$(head -1 testdata/solutions.txt)" | tail -1; echo $?
```

```
solved
0
```

Automated: `sh checks/m1.sh` → `m1 OK: verify.sh OK; headless level 1 solved (10 rows + solved); --version works`.

## 2. `solve` finds solutions, and the Boxoban sets solve fast (Success looks like 2)

The Sokoban Wiki example — one level, one right push:

```sh
printf '#####\n#@$.#\n#####\n' > /tmp/one.xsb
./qwenban solve /tmp/one.xsb; echo $?
```

```
R
0
```

A level that cannot be solved says so:

```sh
printf '#####\n#$@.#\n#####\n' > /tmp/sealed.xsb
./qwenban solve /tmp/sealed.xsb; echo $?
```

```
no solution
1
```

A hard Boxoban puzzle (REFERENCES.md pins the file), solved and replayed:

```sh
base=https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409
curl -fsSL "$base/hard/000.txt" -o hard000.txt
head -11 hard000.txt > hard0.xsb        # first puzzle, one level
./qwenban solve hard0.xsb
./qwenban --headless --level 1 --moves "$(./qwenban solve hard0.xsb)" --file hard0.xsb | tail -1
```

The first command prints a winning line of `l u r d` letters (upper case =
push) in well under a second — on this tree it printed
`UdLLrruULrddlluUruuruulDDrDDllddrrUUUUluurDldDrdddlluuRuuurD` — and the
replay ends:

```
solved
```

Automated: `sh checks/m2.sh` → `m2 OK: wiki example -> one right push, exit 0; sealed -> no solution, exit 1`;
`sh checks/m3.sh` → `m3 OK: 20 puzzles (first ten of each set) solved in <=5s each, every solution replays to solved`.

## 3. `h` hints the push and leads to the win (Success looks like 3)

Play the built-in level 1 and press `h` before any move — the box to push
next is marked on the board (reverse video) and the status line reads:

```
hint: push the box at row 8, column 6 up
```

(the box below the player, pushed up — the first push of the committed
solution). Press `h` after every push: it always names the next push from
where you stand, and following them solves the level
(`Solved in 23 moves, 15 pushes. Enter: next level`).

A wrong push can lose the level; then `h` says so. From the start, press
`Up Up Up Right Down` (the box below the player is pushed up three times,
then the box beside it is pushed down into a corner it can never leave):

```
no solution from here: u undo, r restart
```

Matches: that exact line is `18-nohint.txt` in the same evidence
directory; the hint line on the tester's level 3 (same status line, that
level's box) is `05-hint.txt` (`hint: push the box at row 8, column 8
down`).
`u` takes the push back and `h` leads on again.

Automated: `sh checks/m6.sh` → `m6 OK: h leads push by push to the solve; dead corner -> message; u -> hint again`.

## 4. Your own level files play, and progress survives (Success looks like 4)

`testdata/classic.xsb` holds two levels: the Wiki example and a 20×10
board with eight boxes.

```sh
./qwenban play testdata/classic.xsb
```

opens the list titled by the file name, levels numbered from 1:

```
qwenban — classic.xsb
>   1/2
    2/2
arrows/W-S select   Enter play   q quit
```

`Enter` plays level 1 like any built-in; `Right` solves it
(`Solved in 1 moves, 1 pushes. Enter: next level`); `q` quits. Starting
the same file again, the list shows the result:

```
qwenban — classic.xsb
>   1/2 ✓ best 1 moves
    2/2
```

Matches: the file list layout is `15-playlist.txt` (titled with the
tester's `two.xsb`), the solved line is `17-play-solved.txt` (exact), the
per-file mark is `19-playlist-progress.txt` (`>   1/2 ✓ best 1 moves`,
exact); the built-in list keeping `1/100 ✓ best 23 moves` across a restart
is `13-restart-list.txt`.
Progress is stored per level set under `$XDG_DATA_HOME/qwenban/` (default
`~/.local/share/qwenban/`); a fresh `XDG_DATA_HOME` shows no marks.

Automated: `sh checks/m4.sh` → `m4 OK: file list (title, 1/2, 2/2), level 1 solves, level 2 opens, Esc list, quit`;
`sh checks/m5.sh` → `m5 OK: solved mark survives restart under $XDG_DATA_HOME/qwenban/; fresh dir shows none`.

## 5. Bad files give small errors

```sh
: > empty.xsb
printf '#####\n#@   \n#####\n' > open.xsb          # not closed by walls
printf '######\n#@ $ . .#\n######\n' > mismatch.xsb # 1 box, 2 goals
./qwenban solve empty.xsb; echo $?
./qwenban play open.xsb; echo $?
./qwenban solve mismatch.xsb; echo $?
```

Each prints exactly one line naming the file and the level, exit 1, never
a panic:

```
qwenban: empty.xsb: no levels in file
1
qwenban: open.xsb: level 1: not closed by walls
1
qwenban: mismatch.xsb: level 1: 1 boxes but 2 goals
1
```

Automated: `sh checks/m7.sh` → `m7 OK: empty / open-border / boxes!=goals each: solve and play -> one line naming the file, exit 1, no panic`.

## 6. The release plumbing says 0.2.0

`--version` prints `0.2.0` (step 1), CHANGELOG.md has a `## 0.2.0`
section, and `.github/workflows/release.yml` builds the linux/amd64
binary on a `v*` tag, checks the tag matches the version, and publishes
the CHANGELOG section as the release notes (a person pushes the tag).

Automated: `sh checks/m8.sh` → `m8 OK: --version 0.2.0; CHANGELOG has ## 0.2.0; release.yml builds linux/amd64 on v*; README documents solve, hints, files, progress`.

## How to quit

Press `q` — from the level list or from inside a level. qwenban exits with
code 0 and the terminal is exactly as it was before (cursor visible, screen
restored, shell answering). That is the end of the try; nothing to clean up.

Optional full battery, all on this tree today:
`for n in 1 2 3 4 5 6 7 8; do sh checks/m$n.sh; done` → eight `mN OK` lines.