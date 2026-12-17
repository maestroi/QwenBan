# CHECKS — proof per milestone

Each check is a small script that exits 0 exactly when its ACCEPTANCE.md
milestone holds, judged from the product as a person sees it (the binary
is built and run; the TUI is driven with `openloop play`). None of them
needs a merge, a pushed tag or a published release.

- **m1** (M1): `sh checks/m1.sh` — `go build -o qwenban .` succeeds; `./qwenban --version` prints a version; `--level 101`, `--level 0`, `--level abc` and `--bogus` each print one line of error, exit 1, no panic.
- **m2** (M2): `sh checks/m2.sh` — `levels/boxoban000.txt` diffs row for row against puzzles 0–99 of the pinned `unfiltered/test/000.txt` at commit 78011d8 (fetched from the REFERENCES.md URL, `/tmp/opencode/boxoban*` caches as fallback, 100 headers); the game's headless draw of level 1 and level 100 equals puzzle 0's and puzzle 99's rows.
- **m3** (M3): `sh checks/m3.sh` — headless: `--headless --level 1 --moves ''` prints puzzle 0's rows and `not solved`; the level 1 solution ends with four `*` and `solved`, exit 0; a blocked `d` leaves the board unchanged; `--moves x` gives one line, exit 1.
- **m4** (M4): `sh checks/m4.sh` — openloop play: the list shows levels 1–100, arrows/W move the selection, Enter starts it, Esc goes back to the list, q and Esc both quit leaving the terminal as found (the shell answers after).
- **m5** (M5): `sh checks/m5.sh` — openloop play: level 1's board in standard chars, status line `Level 1/100  moves 0  pushes 0` and the key legend on screen; Down/Left/Right into walls count no move, Up pushes (moves 1, pushes 1); a tmux resize 100x40 → 60x20 redraws board and status line in place.
- **m6** (M6): `sh checks/m6.sh` — openloop play: the solution keys reach `Solved in 23 moves, 15 pushes. Enter: next level`, `u` reverts board and counters (22/14, then to 0/0 with the box back), `r` restarts, both after solving too.
- **m7** (M7): `sh checks/m7.sh` — openloop play: solve level 1, Enter starts level 2; `--level 42` starts level 42 directly; solve level 100, Enter returns to the list with `> 100`.
- **m8** (M8): `sh checks/m8.sh` — ci.yml runs go build/vet/test, empty gofmt -l and headless outcomes on push and pull_request; release.yml builds linux amd64 on `v*` tags and publishes with the CHANGELOG section as notes; `--version` prints 0.1.0; README covers install, keys, headless, levels and licence; `levels/LICENSE` is Apache-2.0; the built binary is ignored and none is committed.