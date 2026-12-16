# Changelog

## [0.1.0]

First release.

- 100 levels: the first 100 Boxoban puzzles (google-deepmind/boxoban-levels, Apache-2.0), built into the binary; level N is puzzle N-1, row for row.
- Terminal play: level list (arrows/WASD to select, Enter to play), arrows/WASD to move and push boxes, `u` undo, `r` restart, `Esc` back to the list, `q` quit, alternate screen, resize redraws, terminal restored on exit.
- Solving a level says `Solved in M moves, P pushes. Enter: next level`; Enter plays the next level, after level 100 back to the list.
- `qwenban --level N` starts a level directly; `--version` prints the version; a level outside 1-100 or an unknown flag gives one error line and exit 1, never a panic.
- Headless mode: `qwenban --headless --level N --moves lU` prints the final board and `solved`/`not solved`, exit 0; a blocked move is a no-op, a letter that is no move is a one-line error.
- Linux/amd64 binary published on GitHub Releases, with this section as the release notes.
