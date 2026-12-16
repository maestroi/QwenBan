# TRY-IT — check qwenban yourself

A person's guide to checking this goal: what to install, then numbered steps with the
exact keys or commands and what you should see. Every step was run on this tree; the
output quoted here is real. Screens marked `≈` look like the play-test evidence in
`.git/openloop-evidence/ux/1216-1208-First-play-a-fresh-tester/` (file named); the
rest are from this guide's own runs.

## What to install

- Go 1.27 (`go version` → `go1.27.0 linux/amd64`).
- This repo (a clone or a checkout) and any terminal.

## Build

1. `cd` to the repo and build:

   ```sh
   go build -o qwenban .
   ```

   No output on success.

2. `./qwenban --version` → `dev` (a release build is stamped with its tag's version).

## 1. Play level 1 to solved, undo the last push, solve again (Success #1)

3. `./qwenban` → the level list (matches `01-list-start.txt`):

   ```
   qwenban - Boxoban levels 1-100

   >   1
       2
       3
       ...
      36

   Enter play   arrows/W/S move   q quit
   ```

4. Press `Enter` → `Level 1/100  moves 0  pushes 0` and the board below (matches
   `11-level1-start.txt`):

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

5. Press the arrow keys in this order — the level-1 solution, 23 moves (the same
   keys as WASD `wwwwsssdwwwwdsdwawaaasd`):

   `↑ ↑ ↑ ↑ ↓ ↓ ↓ → ↑ ↑ ↑ ↑ → ↓ → ↑ ← ↑ ← ← ← ↓ →`

   After the first `↑` the status line reads `Level 1/100  moves 1  pushes 1`; the
   counters go up as you move, and a move into a wall counts nothing.

6. After the last `→` the status line reads
   `Solved in 23 moves, 15 pushes. Enter: next level` (≈ `13-solved.txt`):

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
   ```

7. Press `u` → `Level 1/100  moves 22  pushes 14` and the box is back off its goal
   (≈ `14-after-undo.txt`):

   ```
   ##########
   ###    * #
   ## *    *#
   ##  @$.  #
   #####    #
   ####   ###
   #####  ###
   #####  ###
   ##### ####
   ##########
   ```

8. Press `→` again → the solved line again (≈ `15-solved-again.txt`).

9. Press `Enter` → `Level 2/100  moves 0  pushes 0` (matches `16-level2.txt`).

## 2. Every level is the Boxoban level it claims (Success #2)

10. `go test ./internal/levels/ -v` →

    ```
    --- PASS: TestAllMatchPinnedBoxobanFile (0.00s)
    --- PASS: TestLevelShape (0.00s)
    PASS
    ```

    All 100 embedded levels equal puzzles `; 0`–`; 99` of the pinned Boxoban
    `unfiltered/test/000.txt` row for row (against the vendored copy, offline).

## 3. Headless playback (Success #3)

11. `./qwenban --headless --level 1 --moves u` → the board with the box pushed up,
    last line `not solved`, exit code 0 (`echo $?` → `0`):

    ```
    ##########
    ###    . #
    ## .   $.#
    ##    .$ #
    #####    #
    ####   ###
    #####$$###
    #####@ ###
    ##### ####
    ##########
    not solved
    ```

12. `./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n 1` →
    `solved`, exit code 0.

13. `./qwenban --headless --level 1 --moves d` → the board unchanged (row 9 still
    `#####@####` — down is a wall), last line `not solved`: a blocked move does
    nothing, as in the game.

14. `./qwenban --headless --level 1 --moves x` → one error line, exit code 1:

    ```
    qwenban: not a move: 'x' at position 1
    ```

15. `./qwenban --level 101` → `qwenban: level 101 out of range 1-100`, exit 1;
    `./qwenban --nope` → `qwenban: unknown flag "--nope"`, exit 1.

## 4. Quitting leaves the terminal as it was; resize redraws (Success #4)

16. From the list or from a level press `q` → the shell prompt returns, cursor
    visible, screen as before; typing `echo ok` answers. (The play run driving these
    steps ended 0 and the shell answered after `q`.)

17. Start level 1 again (`Enter` from the list) and resize the terminal window
    smaller (or bigger): the board redraws in place — status line, 10 board rows,
    legend — no stale text. Verified here with `tmux resize-window` 100x40 → 60x20;
    the screen after the resize is the full clean board:

    ```
    Level 1/100  moves 0  pushes 0

    ##########
    ###    . #
    ...
    #####@####
    ##########

    arrows/WASD move  u undo  r restart  Esc list  q quit
    ```

## Quit

18. `q` quits from anywhere (from a level, `Esc` first goes back to the list). The
    terminal is left exactly as it was: cursor shown, screen restored.
