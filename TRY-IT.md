# TRY-IT

Play `qwenban` the way a person does. Each step gives the exact command or
keys and the real output seen (terminal 100x40 unless noted).

1. Build it:

   ```sh
   go build -o qwenban .
   ```

   No output; `./qwenban` exists.

2. Check the version:

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.1.0
   ```

3. See the guard rails:

   ```sh
   ./qwenban --level 0; echo $?
   ```

   ```
   qwenban: level 0 out of range 1-100
   1
   ```

4. Play headless (no terminal needed) — the untouched board of level 1:

   ```sh
   ./qwenban --headless --level 1 --moves ""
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
   ```

5. Headless with the recorded solution — last line flips to `solved`:

   ```sh
   ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -1
   ```

   ```
   solved
   ```

6. Start the game and look at the level list:

   ```sh
   ./qwenban
   ```

   ```
   qwenban - levels 1-100 (Boxoban)

   >   1
       2
       3
       4
       5
       6
       7
       8
       9
      10
      11
      12
      13
      14
      15
      16
      17
      18
      19
      20
      21
      22
      23
      24
      25
      26
      27
      28
      29
      30
      31
      32
      33
      34
      35
      36

   up/down or W/S select  Enter play  q or Esc quit
   ```

7. Press `Enter` (level 1 is selected). The board appears:

   ```
   Level 1/100  moves 0  pushes 0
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
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

8. Press the up arrow once: the box above the player is pushed one square up,
   the counters tick:

   ```
   Level 1/100  moves 1  pushes 1
   ```

   and row 7 of the board now reads `#####$$###` (two boxes side by side).

9. Press `u`: the push is undone, box and counters go back:

   ```
   Level 1/100  moves 0  pushes 0
   ```

   (the screen is exactly the screen from step 7).

10. Play the level out with the keys `w w w w s s s d w w w w d s d w a w a a
    a s d` (the same solution as step 5, as WASD). The status line becomes:

    ```
    Solved in 23 moves, 15 pushes. Enter: next level
    ```

    and the board shows all four goals filled:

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

11. Press `u` once: the counters go back to `moves 22  pushes 14` and the
    level is unsolved again — undo works after solved. Press `r`: the level
    restarts at `moves 0  pushes 0`.

12. Solve again (step 10's keys) and press `Enter`: level 2 loads:

    ```
    Level 2/100  moves 0  pushes 0
    ##########
    ###.#   .#
    # $ .. $ #
    #@$    $##
    ######  ##
    ##########
    ##########
    ##########
    ##########
    ##########
    arrows/WASD move  u undo  r restart  Esc list  q quit
    ```

13. Press `Esc`: back to the level list, selection on 2. Press `q`: the game
    quits, the terminal is exactly as it was before — cursor shown, screen
    restored, shell answers.