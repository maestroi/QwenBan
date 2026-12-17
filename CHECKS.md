# CHECKS — proof per milestone

Each check is a small script that exits 0 exactly when its ACCEPTANCE.md
milestone holds, judged from the product as a person sees it (the binary
is built and run; the TUI is driven with `openloop play`, resizes with
tmux). None of them needs a merge, a pushed tag or a published release.

- **m1** (M1): `sh checks/m1.sh` — `go build -o qwenban .` succeeds; `--version` prints `qwenban 0.1.0`, exit 0; `--level 101`, `--level 0`, `--level abc` and `--bogus` each print one line of error, exit 1, no panic.
- **m2** (M2): `sh checks/m2.sh` — `levels/boxoban000.txt` diffs row for row against the first 1200 lines of the pinned `unfiltered/test/000.txt` at commit 78011d8 (fetched from the REFERENCES.md URL, /tmp caches as fallback; 100 `; N` headers), and the game's drawing of level 1 and level 100 equals puzzle 0's and puzzle 99's rows.
- **m3** (M3): `sh checks/m3.sh` — headless: `--headless --level 1 --moves ''` prints puzzle 0's rows and `not solved`, exit 0; the level 1 solution ends with four `*` and `solved`, exit 0; a blocked `d` leaves the board unchanged; `--moves x` gives one line of error, exit 1, no panic.
- **m4** (M4): `sh checks/m4.sh` — openloop play: the list shows levels 1–100 with `> 1` selected, arrows/W move the selection, Enter starts it, Esc returns to the list, q and Esc both quit leaving the shell answering after (terminal restored).
- **m5** (M5): `sh checks/m5.sh` — openloop play + tmux resize: board in standard chars, status line `Level 1/100  moves 0  pushes 0` and key legend on screen; Down/Left/Right into walls count nothing; Up pushes (moves 1 pushes 1, `#####$$###`); a 100x40 → 60x20 resize redraws board and status line in place.
- **m6** (M6): `sh checks/m6.sh` — openloop play: `u` undoes moves and pushes with the box coming back (`#####$ ###`), repeatedly; after solving, `u` reverts to `moves 22 pushes 14` and `r` restarts to `moves 0 pushes 0` with the board back.
- **m7** (M7): `sh checks/m7.sh` — openloop play: level 1's solution reaches `Solved in 23 moves, 15 pushes. Enter: next level` and Enter starts level 2; `--level 42` starts level 42 directly; level 100 solved (22 moves, 9 pushes), Enter returns to the list with `> 100`.
- **m8** (M8): `sh checks/m8.sh` — ci.yml runs go build/vet/test, empty gofmt -l and headless outcomes on push and pull_request; release.yml builds linux amd64 on `v*` tags and publishes with the CHANGELOG section as notes; `./qwenban --version` prints 0.1.0; README covers install, keys, headless, levels and licence; `levels/LICENSE` is Apache-2.0; the built binary is ignored and none is committed.