# TRY-IT — check the qwenban goal yourself

What you need: Go 1.27 or newer (`go version` → `go1.27.0 linux/amd64` here),
a terminal, about ten minutes. Step 10 needs network access (it re-downloads
the Boxoban file). Every step below was run while writing this guide; the
quoted outputs are real, and the evidence files live in `.git/openloop-evidence/`.

## Build

1. At the repo root, build:

       go build -o qwenban .

   No output, exit code 0; `qwenban` appears at the repo root (git-ignored).

2. Check the version:

       ./qwenban --version

   You should see exactly:

       qwenban 0.1.0

   Matches `.git/openloop-evidence/m1.txt`: `m1: OK — binary built,
   --version prints one line: qwenban 0.1.0`.

## 1. Play level 1 to solved, undo the last push, solve again
(Success looks like #1: counters match the moves made.)

3. Start the game:

       ./qwenban

   You should see the level list — title `qwenban - Sokoban, Boxoban levels
   1-100`, level `>   1` selected, footer `up/down or w/s select  Enter play  q/Esc quit`. Matches `.git/openloop-evidence/ux/1216-0231-First-play-a-fresh-tester/01-start-list.txt`.

4. Press Enter. You should see the level 1 board (10 rows of `#`, spaces,
   `.`, `$` and `@`), the status line `Level 1/100  moves 0  pushes 0` and the
   hint `arrows/WASD move  u undo  r restart  Esc list  q quit`. Matches
   `.../02-level1.txt`.

5. Press the Down arrow (a wall is below the player). Nothing should move and
   the counters stay `moves 0  pushes 0` — a blocked move counts no move.
   Matches `.../03-after-down.txt` (byte-identical to 02).

6. Press these 23 arrow keys in order (the Boxoban solution of puzzle 0,
   `UUUUdddrUUUURdrUlULLLdR`; letter case does not matter):

       Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right

   You should see the solved line, with counters matching the 23 keys pressed:

       Solved in 23 moves, 15 pushes. Enter: next level

   Matches `.../06-solved.txt`; my fresh play run of exactly these steps
   reported `play: 16 steps passed`.

7. Press `u` (undo). The last push rolls back with its box and the status
   line becomes:

       Level 1/100  moves 22  pushes 14

   Matches `.../08-after-undo.txt`.

8. Press Right. The box goes back onto the goal and the solved line returns:
   `Solved in 23 moves, 15 pushes. Enter: next level`.

9. Press Enter. Level 2 opens:

       Level 2/100  moves 0  pushes 0

   Matches `.../09-level2.txt`. (`r` restarts a level at any time, solved or
   not — `.git/openloop-evidence/m3.txt` checks r and this whole path:
   `m3: OK — solved line 'Solved in 23 moves, 15 pushes', u rolls back the
   push, r restarts, both after solving, Enter goes to level 2`.)

## 2. Every level is the Boxoban puzzle it claims
(Success looks like #2: level N is puzzle N-1, row for row.)

10. Re-download the pinned Boxoban file and compare:

       sh scripts/check_levels.sh

    You should see the URL being fetched and then:

        check_levels: OK — levels 1-100 equal Boxoban puzzles 0-99

    (my fresh run above). `.git/openloop-evidence/m4.txt` compares all 100
    boards read from the built binary against puzzles 0–99 as well:
    `m4: OK — all 100 boards equal Boxoban puzzles 0-99 row for row; list
    holds 100 levels`.

## 3. Headless mode
(Success looks like #3: board + `solved`/`not solved`, exit 0; bad letter →
one-line error, exit 1; blocked move does nothing.)

11. Play a solution headlessly:

       ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR

    You should see the final board, then `solved` as the last line, exit code 0:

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

12. A blocked move does nothing, as in the game:

       ./qwenban --headless --level 1 --moves l

    Level 1 has a wall to the left, so the board is unchanged and the last
    line is `not solved`, exit code 0.

13. A letter that is no move is a one-line error:

       ./qwenban --headless --level 1 --moves x; echo $?

    You should see:

        qwenban: bad move 'x': moves are l u r d (upper case = push)
        1

    Matches `.git/openloop-evidence/m5.txt` (`m5: OK — solutions end 'solved'
    exit 0 with the 10-row board; blocked move changes nothing; bad letter:
    one line, exit 1`). The whole set in one go:
    `sh scripts/headless_check.sh ./qwenban` → `headless_check: OK`.

## Also worth a minute: direct start, and the end of level 100

14. `./qwenban --level 5` opens level 5 directly (`Level 5/100  moves 0  pushes 0`);
    press Escape and you are back on the list with `>   5` selected (my fresh
    play run: `play: 7 steps passed`).

15. `./qwenban --level 100`, then press these 22 keys (solution
    `rurrDrdLdDuuLUlDDlDldR`):

        Right Up Right Right Down Right Down Left Down Down Up Up Left Up Left Down Down Left Down Left Down Right

    You should see `Solved in 22 moves, 9 pushes. Enter: next level`; press
    Enter and you are back on the list with `> 100` selected — after level
    100, Enter goes to the list (my fresh play run: `play: 9 steps passed`).

## 4. Clean errors, terminal as it was, resize redraws
(Success looks like #4.)

16. Bad input gives one line and exit code 1, never a panic:

       ./qwenban --level 101; echo $?
       ./qwenban --bogus; echo $?

    You should see `qwenban: level 101 out of range 1-100` then `1`, and
    `qwenban: unknown flag "--bogus"` then `1`.

17. Quitting leaves the terminal exactly as it was: run `./qwenban`, press
    `q` — the game exits, your shell prompt is back, the cursor is shown and
    the screen is as before it started. Same from inside a level (`q`
    directly, or Escape to the list, then `q`). Matches
    `.git/openloop-evidence/m6.txt`: `m6: OK — one-line errors exit 1;
    q/Esc leave the terminal answering; resize redraws (list and mid-level)`.

18. While the list or a level is on screen, resize the terminal window: the
    screen redraws to the new size (the list keeps the selection visible; the
    board keeps its counters). Same m6 evidence.

## How to quit

`q` quits — from the list directly, or from a level (press Escape first if you
want to see the list again). The terminal is left exactly as it was.
