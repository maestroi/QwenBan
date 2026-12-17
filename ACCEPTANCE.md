# ACCEPTANCE.md — is the GOAL really met?

Targets: `qwenban` = a Sokoban game in Go, played in a terminal over SSH. Levels: Boxoban
puzzles 0–99 (google-deepmind/boxoban-levels, file `unfiltered/test/000.txt`, pinned commit
78011d8c86ad423bfb2e1005012393b4c3c24409, Apache-2.0) shipped as levels 1–100. Moves: `l u r d`,
upper case = push. Sokoban chars `# @ + $ * .` and space [from memory: Sokoban Wiki via REFERENCES.md].

Ground truth outside the code: `levels/boxoban000.txt` [known: shipped levels; verified equal, row for
row, to puzzles 0–99 of the pinned file]; pinned copy at `/tmp/opencode/boxoban-pin/000.txt` [known:
exists, 1000 `; N` headers, first bytes `; 0\n##########` via xxd; /tmp may not persist — re-download
from the pinned URL in REFERENCES.md]. `levels/LICENSE` [known] = Apache-2.0. No published solution
vectors in the repo [known]; headless checks use empty/short move strings and board-vs-level comparison.
Repo also has `checks/m1.sh`–`m8.sh` and `verify.sh` [known] (project's own scripts, not required).

M1: Builds, prints version — `go build -o qwenban .` at repo root succeeds; `./qwenban --version`
prints a version; `./qwenban --level 101` and an unknown flag each give a one-line error, exit code 1,
no panic (`./qwenban --level 101; echo $?` prints 1).

M2: Levels match Boxoban — all 100 built-in levels equal puzzles 0–99 of pinned `000.txt`, row for row;
check: compare `levels/boxoban000.txt` against the pinned file (matches today [known]).

M3: Headless play works (MVP) — `./qwenban --headless --level 1 --moves ""` prints level 1's 10 rows
(first `##########`, `@` on row 9, `$` boxes, `.` goals [known from levels file]) and last line
`not solved`, exit 0; with real moves prints final board + `solved`/`not solved`, exit 0; a blocked
move does nothing as in game; a non-move letter: one-line error, exit 1.

M4: Level list, cursor back — `./qwenban` shows levels 1–100, arrows/W/S move a selection, Enter
starts, q/Esc quits, terminal exactly as before (cursor shown, screen restored) [from memory: plain
numbered list with a highlighted row]. Check: run it, quit, shell prompt normal.

M5: Board, moves, push — board drawn in place (alternate screen, no scroll) in standard chars; status
line `Level N/100  moves M  pushes P` plus `arrows/WASD move  u undo  r restart  Esc list  q quit`
[from memory: 10×10 grid, status below it]. Arrows/WASD move one square; a box is pushed when the
square behind is floor/goal; into wall/box = nothing, no move counted. Check: play level 1, counters
track moves/pushes.

M6: Undo and restart — `u` undoes the last move (a push undone with the box), as often as moves were
made; `r` restarts; both still work after solving. Check: push a box, press u, box and counters return.

M7: Solved, next level — when every box is on a goal: status `Solved in M moves, P pushes. Enter: next
level`; Enter starts the next level, after 100 back to the list; `--level N` starts N directly [from
memory]. Check: solve level 1 by hand [unsure: puzzle 0 difficulty] and press Enter.

M8: CI, release, README — a GitHub Actions workflow file exists [known: check `.github/workflows/`]
running `go build`, `go vet`, `go test ./...`, empty `gofmt -l`, and headless checks; local build
prints the release version: `./qwenban --version` prints `0.1.0`; README covers install, keys,
headless, level source + licence; LICENSE ships next to the levels; no binary committed (`.gitignore`).
The push of a tag/Release is a person's action — only the workflow + local version are checked here.
