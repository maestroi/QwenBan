# Changelog

## 0.1.0

- First release: Sokoban over SSH with the 100 Boxoban puzzles built in.
- Level list (arrows/W-S, Enter to play, q/Esc to quit), play screen with
  arrows/WASD, `u` undo, `r` restart, solved line and Enter to the next
  level; alternate screen, resize redraw, terminal left as it was.
- Headless mode: `--headless --level N --moves lurd...` prints the final
  board and `solved`/`not solved`.
- `--level N`, `--version`; one-line errors and exit code 1 for bad input.