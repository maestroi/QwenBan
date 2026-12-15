# Changelog

qwenban's released versions, newest first. The `VERSION` file at the repo
root is the single version source: `qwenban --version` prints it, and
pushing the tag `v<version>` builds the GitHub Release with that section
below as the release notes.

## 0.1.0

- First release of qwenban: the 100 Boxoban puzzles built in as levels
  1–100, a terminal level list (arrows/W-S select, Enter plays, q/Esc
  quits and restores the terminal), the standard Sokoban board characters
  (`# @ + $ * .` and space), push/undo/restart, the
  `Level N/100  moves M  pushes P` status line and the solved flow with
  Enter to the next level, `--level N` direct start, resize redraw, and
  headless play (`--headless --level N --moves <lu...>`) for checks
  without a terminal.
