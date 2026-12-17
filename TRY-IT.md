# TRY-IT — play qwenban in two minutes

Every step below was run in this repo; the outputs are what the terminal
really showed.

1. Build and ask the version:

   ```sh
   go build -o qwenban .
   ./qwenban --version
   ```

   ```
   qwenban 0.1.0
   ```

2. Ask for a level that does not exist — one line of error, exit code 1:

   ```sh
   ./qwenban --level 0; echo $?
   ```

   ```
   qwenban: level 0 out of range 1-100
   1
   ```

3. See level 1 headless, no terminal needed — the level's rows, then the
   outcome:

   ```sh
   ./qwenban --headless --level 1 --moves ''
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

4. Play level 1's solution headless (`l u r d` letters, upper case =
   push) — the last line says `solved`:

   ```sh
   ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n1
   ```

   ```
   solved
   ```

5. Open the level list and start level 1 from it:

   ```sh
   ./qwenban
   ```

   The list shows levels 1 to 100 with `>` on the selection; press
   `Down` (selection moves to 2), then `Enter`. Or skip the list:
   `./qwenban --level 1`.

6. In level 1, press `Up`. The player pushes the box and the counters
   track it:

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

   Level 1/100  moves 1  pushes 1
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

   (`Down`, `Left` and `Right` are walls here: nothing happens and no
   move is counted.)

7. Press `u`: the box comes back and the counters return to
   `moves 0  pushes 0`, the board to `#####@####` on row 9.

8. Press the solution keys — `Up Up Up Up Down Down Down Right Up Up Up
   Up Right Down Right Up Left Up Left Left Left Down Right` (23 moves,
   15 pushes). Every box lands on a goal:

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

   Solved in 23 moves, 15 pushes. Enter: next level
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

9. Press `Enter`: level 2 opens with `Level 2/100  moves 0  pushes 0`.
   Press `q` (or `Esc` for the list, `q` again to quit): the shell
   prompt answers immediately, cursor visible, screen as before.

10. Level 100 is solvable too — 22 moves, 9 pushes:

    ```sh
    ./qwenban --headless --level 100 --moves rurrDrdLdDuuLUlDDlDldR | tail -n1
    ```

    ```
    solved
    ```