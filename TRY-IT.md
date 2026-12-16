# TRY-IT — qwenban

Numbered steps a person follows; each shows the exact command or keys and the real output seen. Build first (Go 1.27, repo root):

```
$ go build -o qwenban .
$ ls qwenban
qwenban
```

1. Print the version:

```
$ ./qwenban --version
0.1.0
```

2. Look at level 1 without a terminal — headless mode prints the level's rows (standard Sokoban characters) and whether it is solved:

```
$ ./qwenban --headless --level 1 --moves ''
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

3. Play level 1 with a known 23-move solution. Moves are the Sokoban letters `l u r d`, either case (upper case = a push):

```
$ ./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'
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

4. Bad input fails cleanly — one line, exit code 1, never a panic:

```
$ ./qwenban --level 0; echo $?
qwenban: level 0 out of range 1..100
1
```

5. Play for real: `./qwenban`. The level list opens — arrows (or W/S) move the selection, Enter starts, `q`/Esc quits. Press Down once; the `>` marker moves from 1 to 2:

```
qwenban - Sokoban, 100 Boxoban levels

>   1
    2
    3
...
   15

Up/Down or W/S select  Enter play  q quit
```

6. Press Enter. Level 1 opens on an alternate screen: the 10×10 board, the status line and the legend:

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

7. Press Up once. The player walks into the box below him and pushes it (the box at row 7 moves to row 6), and the counters count the move and the push:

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

8. Press `u` — the push is undone, box and counters revert: `Level 1/100  moves 0  pushes 0`. Press `r` — the level restarts.

9. Solve level 1 with the arrows, following the same 23-move solution as step 3 (Up ×4, Down ×3, Right, Up ×4, Right, Down, Right, Up, Left, Up, Left ×3, Down, Right). With every box on a goal the status line says:

```
Solved in 23 moves, 15 pushes. Enter: next level
```

10. Press `u` (undo still works after solving): `Level 1/100  moves 22  pushes 14`. Press Right again to push the last box back onto its goal — the solved line returns.

11. Press Enter — level 2 starts (`Level 2/100  moves 0  pushes 0`). Press Esc — back to the list, selection on the level just played. Press `q` — the program ends and the terminal is exactly as it was: cursor shown, screen restored, shell answering.

12. Prove a milestone any time, e.g.:

```
$ sh checks/m1.sh
m1: OK (version: 0.1.0)
```

All six milestone proofs are in CHECKS.md (`sh checks/m2.sh` drives the whole game with `openloop play`).