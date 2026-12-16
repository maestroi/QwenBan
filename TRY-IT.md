# TRY-IT — play qwenban yourself

Every step below was run in this repo; the outputs quoted are the real
ones. Build first:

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

2. **Open the level list.**

   ```sh
   ./qwenban
   ```

   The screen shows the levels 1–100 with level 1 selected:

   ```
   qwenban — Boxoban levels 1-100
   up/down/W/S move  Enter start  q quit

   >   1
       2
       3
   ...
    15
   ```

3. **Move the selection and start a level.** Press `Down Down` (the
   marker moves to 3), then `Enter`:

   ```
   Level 3/100  moves 0  pushes 0
   arrows/WASD move  u undo  r restart  Esc list  q quit
   ```

   with the 10×10 board of level 3 above it. Press `q` to quit — the
   terminal is exactly as you left it.

4. **Play level 1 to solved.** Start it with `./qwenban --level 1`
   (the board is Boxoban puzzle 0):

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

   Press `Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right
   Up Left Up Left Left Left Down Right` (arrows; WASD works too). The
   status line becomes:

   ```
   Solved in 23 moves, 15 pushes. Enter: next level
   ```

5. **Undo and redo the last push.** Press `u`: the board and counters
   revert to `Level 1/100  moves 22  pushes 14`; press the last arrow
   (`Right`) again and the `Solved in 23 moves, 15 pushes.` line comes
   back. `r` restarts the level from `moves 0  pushes 0` — and both
   `u` and `r` keep working after the level is solved. `Enter` starts
   level 2 (`Level 2/100  moves 0  pushes 0`).

6. **Play headless, no terminal needed.**

   ```sh
   ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
   ```

   prints the final board and its outcome as the last line:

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

   A blocked move does nothing: `./qwenban --headless --level 1 --moves
   d` prints the untouched board and `not solved`, exit 0.

7. **Bad input gives one line and exit 1.**

   ```sh
   ./qwenban --level 0
   qwenban: level 0 out of range 1-100
   ./qwenban --bogus
   qwenban: unknown flag "--bogus"
   ./qwenban --headless --level 1 --moves x
   qwenban: bad move letter "x"
   ```

8. **Finish the set.** `./qwenban --level 100`, solve it with
   `Right Up Right Right Down Right Down Left Down Down Up Up Left Up
   Left Down Down Left Down Left Down Right` → `Solved in 22 moves, 9
   pushes. Enter: next level`, then `Enter` returns to the list with
   level 100 selected (`> 100`).