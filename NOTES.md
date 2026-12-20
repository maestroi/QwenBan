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

- [solo] (2026-12-20, goal 2: solver, hints, own level files, progress) Built
  on the 0.1.0 game. Verified, with real output:
  - `go build -o qwenban .` OK; `gofmt -l .` empty; `go vet ./...` clean;
    `./verify.sh` → `verify: OK`; `go test ./...` → ok for qwenban,
    levels, progress, sokoban, solver, xsb.
  - Solver: new `solver/` package (A* over pushes, dead-square + freeze
    pruning, Hungarian box-to-goal matching heuristic). Unit tests: Wiki
    example → `R` (replays solved), corner deadlock → ErrNoSolution, dead
    square prune, mid-position PushFrom, malformed rows. First ten puzzles of
    `hard/000.txt` and of `unfiltered/test/000.txt` each solved < 40 ms and
    replayed to solved (`go test ./solver/ -run 'TestHard|TestUnfiltered' -v`:
    hard 0-9 in 1.9-38.9 ms; unfiltered in 0.1-2.7 ms). Stress: all 999 hard
    puzzles solved, total 16.587 s, worst 440 ms at puzzle 318.
  - `./qwenban --version` → `qwenban 0.2.0` (rc 0).
  - `./qwenban solve /tmp/opencode/qb/t.xsb` (Wiki example) → `R` rc 0;
    dead level → `no solution` rc 1; empty file → `qwenban:
    /tmp/opencode/qb/empty.xsb: no levels` rc 1; unclosed → `...open.xsb:
    level 1: not closed by walls` rc 1; boxes≠goals → `...: level 2: 2 boxes,
    1 goals` rc 1; missing file → `open ...: no such file or directory` rc 1;
    all one line, no panic.
  - Headless replay on a file: `--headless --file h0.xsb --level 1 --moves
    <solution>` → board + `solved`; `--level 2` on a 1-level file → `level 2
    out of range 1-1` rc 1; `--file` without `--headless` → error rc 1.
  - `openloop play` (tmux, 100x40): level 1 `h` → status `hint: push the box
    at row 8, column 6 up` and board row `#####H ###`; after the push the
    hint is gone (`absent hint: push`, status `Level 1/100  moves 1  pushes
    1`); `h` again → new hint; wrong push (w d w, moves 3 pushes 2) → `h` →
    `hint: push the box at row 6, column 7 up` with `####  H###`; dead
    position (`play dead.xsb`) → `no solution from here: u undo, r restart`,
    `r` → moves 0. 17/10/12 steps passed per run.
  - `play` on external files: `t.xsb` → list `qwenban - t.xsb  levels 1-1`,
    Enter → `Level 1/1  moves 0  pushes 0`, Right → `Solved in 1 moves, 1
    pushes` with board `# @*#`; 20x10 eight-box file renders (`#  $$$$  #`,
    `#   .... #`); Boxoban `; N` file (2 puzzles) → level 2 renders 10x10.
  - Progress: with `XDG_DATA_HOME` set, solving built-in level 1 (23-move
    script) → quit → restart shows `✓ best 23 moves`; `rm -rf` the dir →
    `absent ✓`; t.xsb's best 1 marks only its own list (`absent ✓ best 1
    moves` on the built-in list); `$XDG_DATA_HOME/qwenban/` holds the JSON
    (per-file store, path-hashed name). Unit tests cover record/reload,
    worse-not-saved, better-saved, per-file separation, default
    `~/.local/share/qwenban` via Dir().
  - Checks: `sh checks/m1.sh`..`m8.sh` all OK (m8's version pin reworked to
    compare against main.go's manifest version — it hardcoded 0.1.0, which
    the 0.2.0 bump breaks); new `checks/g2m1.sh`..`g2m8.sh` all OK, listed in
    CHECKS.md with the `g2` prefix (m1-m8 names already taken by goal 1).
    g2m4 fetches both sets, splits the first ten of each, solves and replays
    all 20, plus a lower-case replay. TRY-IT steps re-run: every quoted
    output matches (R/0, hard-0 solution `UdLLrruULrddlluUruuruulDrdDuulDrd
    DllddrrUUUUlDrdddlluuRuuuurDD` + `solved`, the three error lines).
  - Docs: README (solve, no solution, play FILE, --file headless, h hints,
    progress location, keys table), CHANGELOG 0.2.0 section, TRY-IT rewritten
    from the recorded output, ARCHITECTURE updated, ci.yml gained
    `Solver on a puzzle of each set` (fetch both, solve, headless replay).
  Could not verify / caveats:
  - CI and release were never run on GitHub (no push/tag here); the ci.yml
    solver step mirrors checks/g2m4.sh, run locally and green. Pushing the
    v0.2.0 tag is a human step; release.yml is unchanged from 0.1.0 and its
    tag/manifest check now compares against 0.2.0.
  - `openloop play` text capture cannot show colors or the cursor; hint
    marking is a plain `H` character, judged from captured text.
  - The default `~/.local/share/qwenban/` path was exercised only via the
    Dir() unit test and by observing files land there; every play check used
    an XDG_DATA_HOME override so progress does not leak into the real dir.
  - Solver optimality is not required (non-goal in GOAL.md); solutions are
    push-optimal-ish via A* with an admissible heuristic but not verified
    fewest-moves.

- [ux] First play, fresh tester, blind until after playing (1220-0707): evidence .git/openloop-evidence/ux/1220-0707-First-play-a-fresh-tester/ (01-16 screens).
  - Played via `openloop play --size 100x40 -- ./qwenban`: no-args list with keys shown and `✓ best 23 moves` from a past session; Down scrolls the 100-level list (selection reached 41, window 23-58); Enter, arrows and W A S D move/push (`moves 4 pushes 2`), `h` marked `H` + `hint: push the box at row 3, column 3 right` after my own moves, u/r/Esc/q all worked, `ended 0`, shell answered after.
  - CLI: `solve classic.xsb` -> `R` exit 0; hard Boxoban puzzle (fetched hard/000.txt #1) solved in 4ms, 62-move replay ends `solved`; empty file / unclosed level / `--level 101` each one-line error exit 1, no panic; `play` without a TTY says to use --headless; `--version` -> 0.2.0.
  - `play classic.xsb` in tmux: list titled `qwenban - classic.xsb  levels 1-1`, solved with Right (`Solved in 1 moves, 1 pushes. Enter: next level`), `✓ best 1 moves` on the list and after a full program restart.
  - Milestones as a player: M1 met, M2 met, M3 met, M4 met (one hard puzzle; fast), M5 met (hint from current position; dead-end message not exercised), M6 met, M7 met, M8 met.
  - Gaps ranked (none blocks use; none breaks GOAL.md, so no fix items): 1) `./qwenban --help` prints `qwenban: unknown flag --help` exit 1 — a first-timer's first probe, README never mentions --help; 2) `Solved in 1 moves, 1 pushes` no pluralisation.
  - later: `--help`/`-h` printing the keys table the screen already shows; pluralise moves/pushes; maybe show level count scrolled position on the list.

- [devops] 1220-0708 Release prep for goal 2 (solver, hints, own files,
  progress). Suggested tag: `v0.2.0` — `git tag -l 'v*' --sort=-v:refname |
  head -1` is empty (no release yet), manifest `var version = "0.2.0"`
  (main.go) and the CHANGELOG 0.2.0 section agree; a person tags the merge,
  OpenLoop releases.
  - CI (ci.yml: push/PR, `cache: true`, steps = verify.sh, headless checks,
    solver on a puzzle of each set) — every step run locally and green:
    `./verify.sh` → `verify: OK`; headless level 1 → `solved`, level 50 →
    `not solved`, `--moves x` → `qwenban: invalid move letter 'x' at
    position 0` rc 1; solver step fetched both pinned sets and printed
    `p0.xsb: 37 moves` / `p1.xsb: 62 moves`, each replay `solved`. No step
    for any later-milestone feature (bench: nothing added).
  - Release (release.yml on pushed `v*` tag) — simulated locally, never
    pushed/tagged: tag-vs-manifest check → `tag and manifest agree: 0.2.0`;
    trimmed linux/amd64 build prints `qwenban 0.2.0`; tarball packaged; the
    awk notes step pulls only the 0.2.0 section (24 lines, stops before the
    0.1.0 header). `gh release create` itself needs the pushed tag (human
    step). Both workflows parse as YAML (python3 yaml.safe_load: ci.yml
    jobs ['test'], release.yml jobs ['release']); actionlint not installed.
  - Docs audit: README covers every user-facing feature GOAL.md names
    (install via Releases or build; run; solve; play FILE + `--file`
    headless; `h` hints incl. `no solution from here`; progress location;
    one-line errors; keys tables); CHANGELOG has the 0.2.0 section; TRY-IT's
    steps come from checks g2m1-g2m8 and the 1220-0707 ux evidence, and it
    was committed after the last GOAL.md change (merge-base check OK);
    ARCHITECTURE.md matches the code (no code change since dcf8c3b).
    No source, test or verify.sh change in this increment.
  - Fresh-clone proof — README install/run instructions alone, real output:

    ```
    $ git clone . $(mktemp -d) && cd <clone>
    $ go build -o qwenban .
    $ ./qwenban --version
    qwenban 0.2.0
    $ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n1
    solved
    $ printf '#####\n#@$.#\n#####\n' > /tmp/opencode/fresh-t.xsb
    $ ./qwenban solve /tmp/opencode/fresh-t.xsb; echo "exit $?"
    R
    exit 0
    ```

    The clone contains no committed binary (gitignored), so this is the
    from-source install the README documents; the Releases download option
    becomes exercisable once v0.2.0 is tagged.
  - Item check passes: `test -s README.md && test -s CHANGELOG.md` and
    TRY-IT.md not older than GOAL.md (0feb45b is an ancestor of dcf8c3b).
