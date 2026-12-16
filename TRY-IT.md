# TRY-IT — play qwenban yourself

Every step below was actually run for this goal; the quoted outputs are
the real ones. Sources: the blind first play's screens under
`.git/openloop-evidence/ux/1216-2336-First-play-a-fresh-tester/`
(named per step), the `[solo]` and `[devops]` blocks of NOTES.md, and
`checks/m1.sh`–`m6.sh`. The steps cover every outcome of GOAL.md's
"Success looks like".

Build first (or download `qwenban-linux-amd64` from GitHub Releases —
README, Install):

```sh
go build -o qwenban .
```

1. **See the version.**

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.1.0
   ```

   Exit code 0 (NOTES.md `[solo]`; `checks/m1.sh`).

2. **Open the level list.**

   ```sh
   ./qwenban
   ```

   The screen shows levels 1–100 with level 1 selected — this matches
   `01-start.txt` from the evidence directory:

   ```
   qwenban — Boxoban levels 1-100
   up/down/W/S move  Enter start  q quit

   >   1
       2
       3
   ...
    15
   ```

   The list scrolls as the selection moves: about 15 levels fit in a
   40-row terminal (`13-list-20-downs.txt`: 20×Down lands on `>  22`).

3. **Move the selection and start a level.** Press `Down` — the marker
   moves to 2 (matches `02-after-down.txt`); press `Down` again (marker
   on 3), then `Enter`:

   ```
   Level 3/100  moves 0  pushes 0
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

   with the 10×10 board of level 3 above it (NOTES.md `[solo]`:
   "`> 1` → Down Down → `> 3` → Enter → `Level 3/100`"). `W`/`S` move
   the selection too (`03-after-w.txt`: `W` from 2 goes back to 1).

4. **Play level 1: push, blocked moves, undo, restart.** Start it with

   ```sh
   ./qwenban --level 1
   ```

   The board is Boxoban puzzle 0 and matches `04-enter-level.txt`:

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

   - Press `Up`: the player pushes the box one square, and the status
     line reads `Level 1/100  moves 1  pushes 1` (matches
     `09-level1-after-up.txt`). Up is the only free direction from the
     start — left, right and down are walls.
   - Press `Right` into the wall: nothing changes and the counters stay
     at 0 (a move into a wall counts no move; matches
     `05-after-right.txt`, counters `moves 0  pushes 0`).
   - Press `u`: the push is undone, box and counters back to
     `moves 0  pushes 0` (`06-after-undo.txt`).
   - Press `r`: the level restarts from `moves 0  pushes 0`
     (`07-after-restart.txt`).

5. **Solve level 1, undo the last push, push again** (Success looks
   like #1). Press the solution arrows
   `Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right`
   (23 moves; WASD works too). The status line becomes:

   ```
   Solved in 23 moves, 15 pushes. Enter: next level
   ```

   — matching `11-solved.txt` (four `*` boxes on the board). The
   counters match the moves made: 23 moves, 15 pushes. Now press `u`:
   the last push is undone, the box comes back, and the line reads
   `Level 1/100  moves 22  pushes 14` (`15-undo-after-solved.txt`).
   Press `Right` again: the `Solved in 23 moves, 15 pushes.` line
   returns (`14-solved-again.txt`). Press `r`: back to `moves 0
   pushes 0` (`16-restart-after-solved.txt`) — `u` and `r` keep working
   after the level is solved. Press `Enter`: level 2 starts,
   `Level 2/100  moves 0  pushes 0` (`12-level2.txt`).

6. **The levels are the Boxoban levels they claim to be** (Success looks
   like #2). Level 1 is puzzle 0 of the shipped Boxoban file, drawn row
   for row. Check it yourself:

   ```sh
   sed -n '2,11p' levels/boxoban000.txt          # puzzle 0 (line 1 is "; 0")
   ./qwenban --headless --level 1 --moves ''     # the game's board for level 1
   ```

   Both print the same ten rows (the second ends with `not solved`,
   since no moves were made — headless always ends with the outcome).
   The same holds for the whole set: `sh checks/m5.sh` diffs all 100
   embedded levels row for row against puzzles 0–99 of the pinned
   `unfiltered/test/000.txt` (commit 78011d8, REFERENCES.md) and exits
   0. The levels' source and their Apache-2.0 licence are named in the
   README and ship at `levels/LICENSE`.

7. **Play headless, no terminal needed** (Success looks like #3).

   ```sh
   ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
   ```

   prints the final board and, as its last line, the outcome — exit
   code 0 (NOTES.md `[solo]`; `checks/m2.sh`):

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
   ```

   Move letters are `l u r d`, either case (upper case = a push, as
   solutions are usually written; the game works out pushes itself). A
   blocked move does nothing, as in the game:

   ```sh
   ./qwenban --headless --level 1 --moves d
   ```

   prints the untouched board and `not solved`, exit 0.

8. **Bad input gives one line and exit 1** (`checks/m1.sh`; NOTES.md
   `[ux]`).

   ```sh
   ./qwenban --level 0
   qwenban: level 0 out of range 1-100
   ./qwenban --level 101
   qwenban: level 101 out of range 1-100
   ./qwenban --bogus
   qwenban: unknown flag "--bogus"
   ./qwenban --headless --level 1 --moves x
   qwenban: bad move letter "x"
   ```

   Each exits 1, no panic.

9. **Finish the set.** `./qwenban --level 100`, solve it with
   `Right Up Right Right Down Right Down Left Down Down Up Up Left Up
   Left Down Down Left Down Left Down Right` → `Solved in 22 moves, 9
   pushes. Enter: next level`, then `Enter` returns to the list with
   level 100 selected (`> 100`) — after level 100 there is no level
   101 (NOTES.md `[solo]`; `checks/m4.sh`).

10. **Resize while playing** (Success looks like #4). With a level
    open, shrink the terminal window: the board and the status line are
    redrawn in place, not scrolled. Run on a tmux window resized
    100x40 → 60x20, the board and `Level 1/100  moves 0  pushes 0` are
    still drawn whole (NOTES.md `[devops]` and `[solo]`).

11. **Quit.** From the level list press `q` (or `Esc`) — the game exits
    and the terminal is exactly as it was: cursor shown, screen
    restored, and your shell answers (type `echo ok` after it exits).
    Inside a level, `q` quits the game; `Esc` goes back to the list
    (quit from there). The first play confirmed the main screen is back
    and the shell answered after exit (NOTES.md `[ux]`: "q/Esc quit and
    shell answers after").
