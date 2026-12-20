# M5 check (strengthened)

- **verified (our build)**: the old `checks/m5.sh` passed vacuously — `#`
  comment lines inside the `printf` `\` chain truncated the step list; sh ran
  the rest as commands and `openloop play` got 0 steps, yet rc=0
  (`play: 0 steps passed` / `m5: OK`, run 2026-12-20).
- **verified**: `openloop play` skips `#` and blank lines in its script
  (per its `--help`), so a quoted heredoc step file is safe; comments belong
  there, never in a shell continuation chain.
- **verified**: resize discriminator — at 100 cols the 54-char key line
  (`arrows/WASD move  u undo  r restart  Esc list  q quit`) sits on one line;
  after `tmux resize-window -x 30` a redrawn screen wraps it (keeps `q quit`
  visible) while an unredrawn one is clipped at col 30. ui.go draws status at
  top, board, then key line ([[Architecture]] layout per ui.go drawLevel).
- **rule learned**: a check script must fail when its steps are skipped —
  count the steps sent and compare to a fixed number (m5.sh WANT=16).
- m5.sh rewritten in commit f1b154a; 16 steps pass, `sh checks/m5.sh` rc=0.