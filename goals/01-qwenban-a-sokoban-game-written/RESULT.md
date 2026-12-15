# Result

Finished: 2026-12-15
Branch: openloop/bench-2026-12-15-1500
PR: https://github.com/maestroi/QwenBan/pull/1

Written by openloop. It is updated as milestones close. Review before merging; nothing is merged automatically.

## Milestones
- **M1** Builds, flags, errors: go.mod plus main.go dispatch; go build -o /tmp/qb 
- **M2** Headless play — the walking skeleton end to end: levels.go embeds the pinned Boxoban 000.txt and parses the "; N" headers, game.go holds t…
- **M3** Every level is the real puzzle: levels 1–100 equal puzzles 0–99 of the pinned 000.txt at commit 78011d8, row for row; the check download…
- **M4** Level list screen: tui.go opens the alternate screen with levels 1–100 in default colors, Up/Down and W/S move the selection, Enter opens …
- **M5** Playing a level — the MVP: the 10×10 board in # @ + $ * 
- **M6** Undo and restart: u undoes the last move with the pushed box coming back, repeatable back to the start; r resets the level; both keep workin…
- **M7** Solve flow: the last box onto the last goal turns the status into "Solved in M moves, P pushes
- **M8** Direct start and resize: --level 42 opens level 42 immediately; resizing the terminal redraws the board in place
- **M9** Done means: CI green on the branch via gh run list; README covers install, keys, headless mode, level source and Apache-2.0 licence; the Apa…

## How it got there
103 commits; besides the milestones, 6 fix items, 5 play tests and 2 regression fixes.