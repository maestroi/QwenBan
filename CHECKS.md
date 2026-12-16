# CHECKS — proof per milestone

Each check is a small script that exits 0 exactly when its ACCEPTANCE.md
milestone holds, judged from the product as a person sees it (the binary
is built and run; the TUI is driven with `openloop play`). None of them
needs a merge, a pushed tag or a published release.

- **m1** (M1): `sh checks/m1.sh` — build; `--version` prints a version, exit 0; `--level 0`, `--level 101`, an unknown flag each print one line of error, exit 1, no panic.
- **m2** (M2): `sh checks/m2.sh` — headless play: level 1 rows equal puzzle `; 0` of the pinned file; a blocked move counts nothing; a free move and a full solution end `not solved`/`solved`, exit 0; a bad letter gives one line, exit 1.
- **m3** (M3): `sh checks/m3.sh` — play level 1 with openloop play: status line, solution keys reach `Solved in 23 moves, 15 pushes. Enter: next level`, `u` reverts board and counters, `r` restarts, Enter starts level 2; a resize redraws the board.
- **m4** (M4): `sh checks/m4.sh` — list 1–100 with moving selection, Enter starts, q/Esc quit leaving the terminal as found (main screen back, shell answers); level 100 solved then Enter returns to a visible list.
- **m5** (M5): `sh checks/m5.sh` — the embedded levels diff row for row against puzzles 0–99 of the pinned 000.txt at commit 78011d8; the game draws them; `levels/LICENSE` (Apache-2.0) ships and the README names source and licence.
- **m6** (M6): `sh checks/m6.sh` — CI workflow runs go build/vet/test, empty gofmt -l and headless outcomes on push and pull_request; release workflow builds linux amd64 on `v*` tags and publishes with the CHANGELOG section as notes; local `v0.1.0` tag builds a binary printing 0.1.0; the built binary is ignored, none committed.