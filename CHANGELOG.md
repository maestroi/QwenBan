# Changelog

## 0.1.0

First release of `qwenban`, a terminal Sokoban game in Go:

- 100 levels: puzzles 0–99 of DeepMind's Boxoban `unfiltered/test/000.txt`
  (pinned commit `78011d8c`), embedded at build time; `go test` diffs them
  row for row against the pinned file; Apache-2.0 licence shipped next to
  the levels.
- Level list (1–100) with selection by arrows/W-S, Enter to play, q/Esc to
  quit; alternate screen, terminal restored exactly on quit, redraw on
  resize.
- Board with the standard Sokoban characters (`# @ + $ * .` and space);
  status line `Level N/100  moves M  pushes P` and key hints; pushing,
  undo (`u`), restart (`r`), both working after solving; solved line
  `Solved in M moves, P pushes. Enter: next level`, Enter advances (and
  returns to the list after level 100).
- `--level N` starts a level directly; `--version` prints the version;
  bad level numbers and unknown flags give a one-line error and exit 1.
- Headless mode `--headless --level N --moves <l u r d>` for checks
  without a terminal: prints the final board and `solved`/`not solved`.
- CI on push and pull request (build, vet, test, gofmt, headless
  outcomes); `v*` tags build the linux/amd64 binary and publish a GitHub
  Release with this section as notes.