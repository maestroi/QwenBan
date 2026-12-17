# TRY-IT — a play session, step by step

Every step below is exactly what I ran (or pressed) and what really
came back. Build first:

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

2. **Open the level list.** Run `./qwenban`. The screen shows levels
   1–100 with the selection on level 1:

   ```
   qwenban — Boxoban levels 1-100
   up/down/W/S move  Enter start  q quit

   >   1
       2
       3
   ...
    100
   ```

3. **Move the selection and start a level.** Press Down twice, then
   Enter (level 3 starts):

   ```
   ##########
   #####. ###
   #####.   #
   #####  $ #
   ##### $###
   ##### .# #
   ###   $  #
   ###    $@#
   ##     .##
   ##########

   Level 3/100  moves 0  pushes 0
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

4. **Back to the list and onto level 1.** Press Esc (back to the list,
   selection kept), then Up twice and Enter — level 1 opens:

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

5. **Push a box.** Press Up: the player walks into the box at row 8 and
   pushes it up one square; the counters go to 1 move, 1 push:

   ```
   Level 1/100  moves 1  pushes 1
   ```

   Walking into a wall (e.g. Down from the start) counts nothing.

6. **Undo it.** Press `u`: the box comes back and the counters return
   to 0/0.

7. **Solve level 1.** Press Up Up Up Up Down Down Down Right Up Up Up
   Up Right Down Right Up Left Up Left Left Left Down Right (23 keys).
   The last box lands on its goal and the status line becomes:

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
   ```

8. **Undo and re-push after solving.** Press `u`: the solved line goes
   back to `Level 1/100  moves 22  pushes 14` and the box is off its
   goal again. Press Right: `Solved in 23 moves, 15 pushes. Enter: next
   level` returns.

9. **Next level, then quit.** Press Enter: level 2 opens
   (`Level 2/100  moves 0  pushes 0`). Press Esc: back to the list.
   Press `q`: the game exits and the shell prompt answers as before —
   cursor shown, screen restored.

10. **Headless, no terminal.** Play level 1 with the solution letters
    (upper case = push; lower case works too):

    ```sh
    ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
    ```

    prints the final board and ends with:

    ```
    ##### ####
    ##########
    solved
    ```

    With no moves it prints the start board and `not solved`:

    ```sh
    ./qwenban --headless --level 1 --moves ''
    ```

11. **Errors, one line each, exit code 1.**

    ```sh
    ./qwenban --level 101; echo $?
    # qwenban: level 101 out of range 1-100
    # 1
    ./qwenban --bogus; echo $?
    # qwenban: unknown flag "--bogus"
    # 1
    ./qwenban --headless --level 1 --moves x; echo $?
    # qwenban: bad move letter "x"
    # 1
    ```

For the automated proof of every milestone, run `sh checks/m1.sh` …
`sh checks/m8.sh` (see CHECKS.md), and `./verify.sh` for the repo gate.