# Try it

Steps a person follows, with the exact command or keys and the real output
seen while verifying (go1.27.0, linux/amd64; terminal 80x24 or larger).

1. Build the game:

       go build -o qwenban .

   No output on success.

2. Check the version:

       ./qwenban --version

       qwenban 0.1.0

3. Play level 1 from the list. Run `./qwenban`; the level list appears
   (levels 1-100 on a 10x10 grid, level 1 selected):

       qwenban - Sokoban: levels 1-100

         1   2   3   4   5   6   7   8   9  10
        11  12  13  14  15  16  17  18  19  20
        ...
        91  92  93  94  95  96  97  98  99 100

       arrows/WASD move  Enter start  q quit

   Press Enter. Level 1's board appears with the status line:

       Level 1/100  moves 0  pushes 0
       arrows/WASD move  u undo  r restart  Esc list  q quit

4. Solve it. Press the arrow keys for puzzle 0's solution
   (Up x4, Down x3, Right, Up x4, Right, Down, Right, Up, Left, Up,
   Left x3, Down, Right — 23 moves, 15 pushes). The last push lands the
   fourth box on a goal and the status line reads:

       Solved in 23 moves, 15 pushes. Enter: next level

5. Undo and redo. Press `u`: the last push is undone with its box and the
   counters go back:

       Level 1/100  moves 22  pushes 14

   Press Right (the last move's direction): the box goes back on the goal
   and the solved line returns:

       Solved in 23 moves, 15 pushes. Enter: next level

6. Go on. Press Enter: level 2 starts fresh:

       Level 2/100  moves 0  pushes 0

   Press Esc: back to the level list. Press `q`: the game quits and the
   terminal is exactly as before (cursor shown, screen restored).

7. Start a level directly:

       ./qwenban --level 5

   opens level 5 (`Level 5/100  moves 0  pushes 0`).

8. Bad input, one line each, exit code 1:

       ./qwenban --level 0
       qwenban: level 0 out of range (want 1-100)

       ./qwenban --level 101
       qwenban: level 101 out of range (want 1-100)

       ./qwenban --bogus
       qwenban: unknown flag "--bogus"

9. Headless mode, no terminal needed. Play level 1 with `u` (one push):

       ./qwenban --headless --level 1 --moves u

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

   `U` gives the same board; `d` (into the wall below the player) leaves
   the board unchanged. A letter that is no move is a one-line error and
   exit 1:

       ./qwenban --headless --level 1 --moves lxl
       qwenban: bad move "x": want l u r d (any case)

   Puzzle 0's winning sequence prints the solved board and ends:

       ./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr | tail -1
       solved

10. Run the checks yourself:

       ./verify.sh
       sh checks/m1.sh   # ... through checks/m7.sh, see CHECKS.md
