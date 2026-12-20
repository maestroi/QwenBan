# NOTES

- [solo] (2026-12-20) Built the whole game from an empty repo (docs only).
  Verified, with real output:
  - `go build -o qwenban .` OK; `./verify.sh` → `verify: OK`; `go test ./...`
    → `ok qwenban`, `ok qwenban/levels`, `ok qwenban/sokoban`.
  - `./qwenban --version` → `qwenban 0.1.0` (rc 0). `--level 0` →
    `qwenban: level 0 out of range 1-100` (rc 1); `--level 101`, `--level -3`,
    `--level x`, `--bogus`, `junk` → one-line error, rc 1, no panic.
  - Headless: `--headless --level 1 --moves ""` → the 10 level rows +
    `not solved` (rc 0); `ll` → identical board (walls block); recorded
    solution `UUUUdddrUUUURdrUlULLLdR` → `solved` (rc 0); its lower-case form
    prints the same board; `lu!x` → `qwenban: invalid move letter '!' at
    position 2` (rc 1, one line).
  - M2: fetched the pinned `unfiltered/test/000.txt` and `LICENSE`
    (commit 78011d8); all 100 levels equal puzzles 0-99 row for row (compared
    through the game's own headless output, 10x10, 4 `$`/4 `.` each);
    `levels/LICENSE` diffs clean against the pinned Apache-2.0 LICENSE;
    README names the source. `sh checks/m1.sh`..`m8.sh` → all `OK`.
  - Drove the TUI with `openloop play` (tmux): list shows
    `qwenban - levels 1-100 (Boxoban)` and 1..36; Down Down + Enter →
    `Level 3/100  moves 0  pushes 0`; Esc → list; q → `ended 0` and the
    pre-program screen text is back (alt screen left, shell answers).
  - Level 1 playthrough: `w` → `Level 1/100  moves 1  pushes 1` and row 7
    `#####$$###` (box pushed); `u` → screen byte-identical to the pre-move
    screen; `r` → counters 0, screen identical; WASD solution →
    `Solved in 23 moves, 15 pushes. Enter: next level` with all four `*` on
    the board; `u` after solved → `moves 22  pushes 14`; Enter →
    `Level 2/100` showing puzzle 1's rows; Esc → list with selection on 2.
  - Resize: tmux `resize-window` 80x24→100x40 redraws in place (title back at
    line 1, window grows to 36 items; board view keeps status at line 1);
    15/15 stress runs survived resize and quit with status 0. `go test`
    covers after-level-100 → list, undo/restart after solved, list clamping.
  Could not verify / caveats:
  - Cursor visibility after quit: tmux text capture cannot show the cursor
    glyph. The exit writes `\x1b[?25h\x1b[?1049l` (code) and the product-level
    checks (screen restored, shell answers) pass; a visible-cursor eyeball
    check was not possible with the text-only play backend.
  - The CI and release workflows exist and are checked locally (m8: files,
    triggers, steps; local build prints 0.1.0) but were never run on GitHub
    Actions — no push/tag here; a person tags the merge.
  - `levels.TestMatchesPinned` skips when the network is down at test time;
    the hard row-for-row compare lives in `checks/m2.sh` (run with network).
  - One early tmux run looked like the process died after a resize; a 15-run
    stress plus wrapped runs showed clean behaviour — it was my own shell
    chaining misreading `no server running` after a clean quit.
  - `openloop play` has no resize step, so resize was verified with a manual
    tmux session (`tmux resize-window` + `capture-pane`), not in a check.
- [ux] 1220-0647 First play (blind). `openloop play` tmux on pre-filled screen: list Up/Down/Enter/q/Esc clean
  (old text gone, `ended 0`); solved level 1 via 23 arrow keys -> `Solved in 23 moves, 15 pushes`, Enter -> L2;
  WASD counters matched; u after solved 23/15->22/14, r ->0/0; list scrolled to 41 and played; `--level 100`
  loads; resize 100x40->60x20 redrew; `--version` 0.1.0; bad flags exit 1; headless README example `solved`,
  bad 'x' exit 1, blocked 'l' no-op; pinned upstream 000.txt first 100 puzzles byte-identical to levels data.
  Verdicts: M1-M6 met, M7 met except after-100->list (not played), M8 met locally. Gap: `--help` unknown-flag
  exit 1; later: `--help` naming keys, list position indicator, cursor-after-quit unverifiable in text captures.
- [devops] 1220-0651 Release prep. Suggested tag: `v0.1.0` — no `v*` tag exists
  (`git tag -l 'v*'` empty), manifest `var version = "0.1.0"` (main.go) and
  CHANGELOG 0.1.0 agree; a person tags the merge, OpenLoop releases.
  - ci.yml now runs `./verify.sh` (build/vet/gofmt/test) + headless checks on
    push/PR, `cache: true`; release.yml adds a tag-vs-manifest check before
    building. Both parse as YAML (python yaml.safe_load); actionlint not
    installed. Every CI/release step run locally and green: `verify: OK`;
    headless level 1 `solved`, level 50 `not solved`, bad letter rc 1;
    simulated v0.1.0 release: tag/manifest agree, trimmed linux/amd64 build
    prints `qwenban 0.1.0`, awk pulls the 0.1.0 CHANGELOG section into notes.
    m8.sh sync'd to the new ci.yml shape (it grep'd the old steps).
  - Re-ran what TRY-IT cites: arrow-key solution (Up×4 Down×3 Right Up×4
    Right Down Right Up Left Up Left×3 Down Right) → `Solved in 23 moves, 15
    pushes. Enter: next level` (24 steps passed, screen == E/12-solved.png);
    u → `moves 22  pushes 14`, Right again → solved line back; Esc from level
    1 → list selection on 1; tmux `resize-window -x 60 -y 20` → board redraws
    in place, status at line 1; `--bogus` → `qwenban: unknown flag --bogus`
    rc 1; `lu!x` → `qwenban: invalid move letter '!' at position 2` rc 1;
    `sh checks/m2.sh` → `m2: OK (100 levels match the pinned file, LICENSE
    shipped, README names the source)`; all m1-m8 OK; REFERENCES.md links all
    answer 200 today.
  - Fresh clone per README source instructions (`git clone . $(mktemp -d)`):
    ```
    $ go build -o qwenban .
    (no output, rc=0)
    $ ./qwenban --version
    qwenban 0.1.0
    $ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -1
    solved
    $ ./qwenban --level 0; echo $?
    qwenban: level 0 out of range 1-100
    1
    ```
  - Caveat: `checks/m5.sh` is stale — its inline comments sit after `\`
    continuations, so sh runs them as commands ("expect #####@####: not
    found") and `openloop play` gets 0 steps yet exits 0 ("m5: OK" vacuously).
    Pre-existing, outside this increment's scope; the behaviours it meant to
    prove are covered by m6/m7 plays and my runs above. Not fixed here
    (never change checks beyond the m8 sync this increment required).

- m5 rewrite (fix item, commit f1b154a): old script confirmed vacuous —
  `sh checks/m5.sh` printed `play: 0 steps passed` + `m5: OK` rc=0 (comments
  broke the printf chain; sh ran `expect #####@####` etc. as commands). New
  script: quoted-heredoc step list (no continuation to truncate), a step-count
  guard (16) that fails on truncation, and a private-tmux resize segment
  (100→30 cols: the 54-char key line wraps if redrawn, is clipped if not).
  Evidence: bad expect → `m5: openloop play failed` rc=1; WANT=99 →
  `m5: step list truncated (16 of 99 steps)`; real run →
  `play: 16 steps passed` / `m5: OK` rc=0; `./verify.sh` → `verify: OK`.
- [qa] sh checks/m5.sh → `play: 16 steps passed` / `m5: OK` rc=0; ./verify.sh → `verify: OK` rc=0. | Negative tests on /tmp copy: WANT=99 → `m5: step list truncated (16 of 99 steps)`; wrong expect → `m5: openloop play failed` rc=1; old script (git ce39f758) still vacuous (`play: 0 steps passed`, rc=0), so the fix changed observed behaviour — the guard + quoted heredoc make skipping steps fail. | openloop play --help confirms `#` comments are skipped, so heredoc comments cannot break the chain; independent play run (11 steps) showed the board chars, key line, `moves 1  pushes 1` after w, unchanged counters after blocked a. M5's ACCEPTANCE check (board chars, counters, resize redraw) is now met by real output; no user-facing feature changed in this check-only increment.
