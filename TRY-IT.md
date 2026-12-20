# Try it

Numbered steps a person follows. Each step gives the exact command or
keys, then the real output seen when running it (Go 1.27, linux/amd64).

## 1. Build it

```sh
go build -o qwenban .
```

No output; a `qwenban` binary appears in the current directory.

## 2. Check the version

```sh
./qwenban --version
```

Output:

```text
qwenban 0.1.0
```

Exit code 0.

## 3. See level 1 without playing

```sh
./qwenban --headless --level 1 --moves ""
```

Output (10 rows of 10 characters, then the verdict):

```text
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

Exit code 0.

## 4. Solve level 1 headlessly

```sh
./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR
```

Output:

```text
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

Exit code 0. (Lower-case `uuuu...` gives the identical board: the game
works out pushes itself.)

## 5. See a bad level rejected

```sh
./qwenban --level 101; echo $?
```

Output:

```text
qwenban: level 101 out of range 1-100
1
```

One line, exit code 1.

## 6. Browse the level list in a terminal

Run `./qwenban` in a terminal. The screen shows:

```text
qwenban
Select a level (1-100)
> Level 1
  Level 2
  ...
arrows/W S move  Enter start  q/Esc quit
```

Press `Down` once (the selection moves to `> Level 2`), then `Enter`.
The board appears with:

```text
Level 2/100  moves 0  pushes 0
arrows/WASD move  u undo  r restart  Esc list  q quit
```

Press `Esc` to return to the list, then `q`: the terminal is exactly
as before the launch, cursor shown.

## 7. Push, undo, and re-push on level 1

Run `./qwenban --level 1`. The status line reads
`Level 1/100  moves 0  pushes 0`.

Press `Up` (the player pushes the box above, which moves up one
square):

```text
Level 1/100  moves 1  pushes 1
```

Press `u`: the box returns and the status reads
`Level 1/100  moves 0  pushes 0`. Press `Up` again and the push
happens again. Press `r` and the level restarts at `moves 0  pushes 0`.

## 8. Solve level 1 with the keyboard, then move on

From `./qwenban --level 1`, press in order:

```text
Up Up Up Up  Down Down Down  Right  Up Up Up Up  Right  Down Right
Up Left Up Left Left Left  Down Right
```

The status line reads:

```text
Solved in 23 moves, 15 pushes. Enter: next level
```

Press `Enter`: level 2 starts at `Level 2/100  moves 0  pushes 0`.
Press `q` to quit.

## 9. Check the last level

```sh
./qwenban --headless --level 100 --moves rurrDrdLdDuuLUlDDlDldR | tail -1
```

Output:

```text
solved
```

(Played interactively with `./qwenban --level 100`, the same moves
give `Solved in 22 moves, 9 pushes. Enter: next level`, and `Enter`
returns to the level list.)
