# NOTES

- [solo] Built the whole goal (repo was docs-only). Verified locally, real
  outputs:
  - `go build -o qwenban .` → ok; `./qwenban --version` → `qwenban 0.1.0`
    (exit 0). `./verify.sh` → `verify: OK` (gofmt/vet/build/test).
  - Bad input, one line + exit 1, no panic: `--level 0` →
    `qwenban: level 0 out of range 1-100`; `--level 101` → same shape;
    `--bogus` → `qwenban: unknown flag "--bogus"`;
    `--headless --level 1 --moves x` → `qwenban: bad move letter "x"`.
  - Headless: `--headless --level 1 --moves d` printed puzzle 0's rows +
    `not solved` (blocked move counts nothing);
    `--moves 'UUUUdddrUUUURdrUlULLLdR'` → board with four `*` + `solved`;
    level 100 solution `rurrDrdLdDuuLUlDDlDldR` → `solved`.
  - TUI via `openloop play --size 100x40`: `--level 1` showed
    `Level 1/100  moves 0  pushes 0` + key line; the 23 solution keys
    reached `Solved in 23 moves, 15 pushes. Enter: next level`; `u` →
    `moves 22  pushes 14` with the box back; `r` → `moves 0  pushes 0`;
    replay + `Enter` → `Level 2/100  moves 0  pushes 0`. List: `> 1` →
    Down Down → `> 3` → Enter → `Level 3/100`; q and Esc both quit and
    the shell answered after exit; after quitting from `--level 1`, the
    pre-game main screen (`QB-MAIN-SCREEN`) was back. Level 100 solved +
    Enter returned to the list with `> 100`. Resize 100x40→60x20 (tmux
    I created): board and status line redrawn.
  - Levels: `levels/boxoban000.txt` diffs row-for-row against puzzles
    0–99 of the pinned 000.txt (fetched at commit 78011d8); the game's
    boards for levels 1 and 100 match their puzzles; `levels/LICENSE` is
    Apache-2.0; README names Boxoban and the licence.
  - `checks/m1.sh`…`checks/m6.sh` all exit 0; `openloop gate` →
    `gate: every acceptance check passes`. Local tag `v0.1.0` (never
    pushed) + `go build -o qwenban .` → `--version` prints 0.1.0 and
    `git status` shows the binary ignored.
  - Fixed while building: level list opened with no selection (sel 0);
    solver-side, not product: my BFS transposed x/y (caught by headless
    `not solved`, fixed, re-verified).
  - Could not verify: real GitHub Actions runs and a real GitHub Release
    (would need a push/tag/release, which I must not do) — the two
    workflow files are checked for their required triggers and steps, and
    their local equivalents (build + version, CHANGELOG awk extraction)
    were run. Terminals other than tmux/xterm (ssh clients, Windows
    consoles) were not exercised.
- [ux] First play 1216-2336 (blind tester, played before reading notes): built per README; `--version`→`qwenban 0.1.0` exit 0; `--help`, `--bogus`, `--level 101`, `--headless --level 1 --moves x` each one line of error, exit 1, no panic (M1 met). TUI via `openloop play --size 100x40`: list `> 1`.., arrows/W/S move selection, Enter starts (M4 met); level 1 board/status/keys exact, Up→`moves 1 pushes 1`, Right into wall counts nothing, `u`→0/0, `r`→0/0, 23 solution arrows→`Solved in 23 moves, 15 pushes. Enter: next level`, Enter→`Level 2/100`, `u` after solve→`moves 22 pushes 14`, `r`→0/0 (M3 met); headless README solution→`solved` (M2 met); list scrolls (20×Down from sel 2→22), q/Esc quit and shell answers after (M4); raw pty: one clear on entry, alt-screen enter/exit, no per-frame flicker; level 1 rows == puzzle 0 of levels/boxoban000.txt (M5 spot-met, LICENSE present, README names source). M6 cannot tell (needs push); resize cannot tell with openloop play (no resize step; author notes claim it). Nothing stopped play; no GOAL breakage found, so no fix items. later: `--help` (a fresh user tries it; GOAL silent, README covers keys), list key line omits Esc, no hint the 100-level list scrolls.
