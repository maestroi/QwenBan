# TRY-IT — check the qwenban goal yourself

Every command and key below was run on this tree; the quoted output is the
real output. The play-test screenshots are in
`.git/openloop-evidence/ux/1216-0929-First-play-a-fresh-tester/` (named per
step below). The steps follow what the checks in `checks/` (m1–m8, see
CHECKS.md) and the first-play test actually ran, and cover every outcome in
GOAL.md's "Success looks like".

## What to install / build

- Go 1.27 (`go version` → `go1.27.0 linux/amd64`). tmux is needed only for
  the automated terminal check in step 7.
- Build at the repo root:

  ```sh
  go build -o qwenban .
  ```

  No output means success. (Or download `qwenban-linux-amd64` from the
  v0.1.0 release, `chmod +x` it, and use it in place of `./qwenban`.)

## 1. It builds and prints its version

```sh
./qwenban --version; echo $?
```

You should see:

```
0.1.0
0
```

Automated: `sh checks/m1.sh` → `m1 OK: build succeeded, --version prints 0.1.0 (exit 0)`.

## 2. Play level 1 from the list to solved (Success looks like 1)

1. Type `./qwenban` — the level list (screenshot `01-list.png`):

   ```
   qwenban — Boxoban levels
   >   1/100
       2/100
       ...
   arrows/W-S select   Enter play   q quit
   ```

2. Press `Enter` — level 1, the board of Boxoban puzzle 0 (screenshot
   `04-level1-board.png`):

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
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

3. Press `Up` — the box is pushed and the counters match the move made:

   ```
   #####$$###
   #####@ ###
   ##### ####

   Level 1/100  moves 1  pushes 1
   ```

4. Press `u` — the push is undone, status back to
   `Level 1/100  moves 0  pushes 0` (screenshot `07-undo.png`). Press `r` —
   the level restarts, same status (screenshot `08-restart.png`).
5. Read the committed level-1 solution:

   ```sh
   head -1 testdata/solutions.txt
   ```

   ```
   UUUUdddrUUUURdrUlULLLdR
   ```

   Press the matching arrows (u=Up, d=Down, l=Left, r=Right; case does not
   matter): `Up Up Up Up`, `Down Down Down`, `Right`, `Up Up Up Up`,
   `Right`, `Down`, `Right`, `Up`, `Left`, `Up`, `Left Left Left`, `Down`,
   `Right`. The status line becomes:

   ```
   Solved in 23 moves, 15 pushes. Enter: next level
   ```

   (screenshot `06-solved.png` shows the same board solved by the
   first-play tester's own 29-move path: `Solved in 29 moves, 13 pushes.
   Enter: next level`.)
6. Press `u` — `Level 1/100  moves 22  pushes 14`: undo works after the
   level is solved (screenshot `15-undo-after-solved.png` shows the same on
   the tester's path). Press `Right` — the solved line returns. Press
   `Enter` — `Level 2/100  moves 0  pushes 0` (screenshot `10-level2.png`).

Automated: `sh checks/m4.sh` → `play: 25 steps passed` /
`m4 OK: list -> level 1 board = puzzle 0, arrow push, undo, restart,
scroll, quit`; `sh checks/m5.sh` → `m5 OK: solved level 1 (23 moves, 15
pushes), Enter -> level 2, undo/restart work`. A 46-step replay of steps
1–6 above passed: `play: 46 steps passed`.

## 3. Every level is the Boxoban level it claims to be (Success looks like 2)

```sh
go test -count=1 -run 'TestLevelsMatchBoxoban|TestLevelsShape' ./...
```

You should see (the test fetches the pinned `000.txt` live and diffs all
100 boards row for row; needs network):

```
--- PASS: TestLevelsMatchBoxoban (0.03s)
--- PASS: TestLevelsShape (0.00s)
PASS
ok  	qwenban	0.032s
```

Automated: `sh checks/m2.sh` → `m2 OK: all 100 levels match the pinned Boxoban file`.

## 4. Headless plays and reports (Success looks like 3)

```sh
./qwenban --headless --level 1 --moves "$(head -1 testdata/solutions.txt)"; echo $?
```

prints the final board, `solved` as its last line, exit 0:

```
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
0
```

A letter that is no move — one error line, exit 1:

```sh
./qwenban --headless --level 1 --moves X; echo $?
```

```
qwenban: invalid move 'X' in --moves
1
```

A blocked move does nothing, as in the game — `l` on level 1 walks into the
wall, the board is unchanged, `not solved`, exit 0:

```sh
./qwenban --headless --level 1 --moves l; echo $?
```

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
not solved
0
```

Automated: `sh checks/m3.sh` → `m3 OK: bad letter -> one line exit 1;
committed solution -> 10 rows + solved, exit 0`; `sh checks/m6.sh` (also
covers `--level 0`, `--level 101`, `--bogus`, `--headless` without a level:
one line each, exit 1, no panic).

## 5. Start a level directly

```sh
./qwenban --level 7
```

opens on `Level 7/100  moves 0  pushes 0` with the board of Boxoban puzzle
6 (real screen):

```
##########
#    .@###
#$$#$$####
#  #  ####
#  #.#####
#   ######
#     ####
#   . ####
#. #######
##########

Level 7/100  moves 0  pushes 0
arrows/WASD move  u undo  r restart  Esc list  q quit
```

`--level 100` draws level 100 too (screenshot `13-level100.png`).

## 6. Bad inputs give small errors

```sh
./qwenban --level 101; echo $?
./qwenban --bogus; echo $?
./qwenban --headless; echo $?
```

```
qwenban: level 101 out of range 1-100
1
qwenban: flag provided but not defined: -bogus
1
qwenban: --headless needs --level 1-100
1
```

## 7. Quitting and resizing respect the terminal (Success looks like 4)

- From a level, press `Esc` — back to the level list (screenshot
  `09-esc-list.png`). Press `q` — from the list or from inside a level,
  qwenban exits with code 0 and leaves the terminal exactly as it was:
  screen restored, cursor shown, shell alive.
- Resize the terminal window while a level is open — the board and the
  status line redraw intact (and the list viewport redraws to the new
  height).

Automated: `sh checks/m7.sh` → `play: 5 steps passed` / `play: 7 steps
passed` / `m7 OK: quit from list/level restores the terminal; resize
redraws` (quit from list, quit from a level, list resize 80x24→80x40,
board resize mid-level 80x24→60x20, via tmux).

## 8. How to quit

Press `q` — from the level list or from inside a level. qwenban exits with
code 0 and the terminal is exactly as it was before (cursor visible, screen
restored, shell answering). That is the end of the try; nothing to clean up.

Optional full battery, all on this tree today:
`for n in 1 2 3 4 5 6 7 8; do sh checks/m$n.sh; done` → eight `mN OK` lines.
