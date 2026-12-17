# TRY-IT — play qwenban

Numbered steps; every output below is what really appeared (terminal
screens via `openloop play`, 100x40).

1. Build:

   ```sh
   go build -o qwenban .
   ```

   (no output on success)

2. Version:

   ```sh
   ./qwenban --version
   ```

   ```
   qwenban 0.1.0
   ```

3. Bad input is a one-line error, exit 1:

   ```sh
   ./qwenban --level 0; echo $?
   ```

   ```
   qwenban: level 0 out of range (1-100)
   1
   ```

4. Open the level list: `./qwenban`. The screen shows levels 1–100,
   the selection `[  1]` bracketed, and the hint line:

   ```
   qwenban - levels 1-100

   [  1]     2      3      4      5      6      7      8      9     10
     11     12     13     14     15     16     17     18     19     20
     21     22     23     24     25     26     27     28     29     30
     31     32     33     34     35     36     37     38     39     40
     41     42     43     44     45     46     47     48     49     50
     51     52     53     54     55     56     57     58     59     60
     61     62     63     64     65     66     67     68     69     70
     71     72     73     74     75     76     77     78     79     80
     81     82     83     84     85     86     87     88     89     90
     91     92     93     94     95     96     97     98     99    100

   arrows/W-S select  Enter play  q/Esc quit
   ```

5. Press `Down` (selection jumps to 11), `w` (back to 1), `s` (to 11),
   then `Enter` — level 11 opens. Press `q`: the game exits and the
   terminal is exactly as before (cursor back, screen restored).

6. Start level 1 directly: `./qwenban --level 1`. Board of Boxoban
   puzzle 0, status and hints:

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

7. Press `Up` twice: the box at the player's front is pushed up, the
   counters follow (`moves 2  pushes 2`). Press `Left` (a wall):
   nothing happens, still `moves 2  pushes 2`. Press `u`: the last push
   is undone with its box, `moves 1  pushes 1`. Press `r`: back to
   `moves 0  pushes 0`.

8. Solve level 1 with the arrow keys — the Boxoban puzzle 0 solution
   `UUUUdddrUUUURdrUlULLLdR` (upper case = push):

   `Up Up Up Up Down Down Down Right Up Up Up Up Right Down Right Up Left Up Left Left Left Down Right`

   After the last `Right` the line reads:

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

   Level 1/100  moves 23  pushes 15
   Solved in 23 moves, 15 pushes. Enter: next level
   ```

   `u` and `r` still work here (undo, restart). Press `Enter`: level 2
   opens (`Level 2/100  moves 0  pushes 0`). After level 100, `Enter`
   returns to the list.

9. Headless, no terminal needed — play the same solution and read the
   result:

   ```sh
   ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
   ```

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

   A letter that is no move is a one-line error, exit 1:

   ```sh
   ./qwenban --headless --level 1 --moves x; echo $?
   ```

   ```
   qwenban: invalid move "x" (want l u r d)
   1
   ```

10. Quit from a level with `Esc` (back to the list) or `q` (exit); from
    the list, `q` or `Esc`. The terminal is left exactly as it was.