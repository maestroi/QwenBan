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
- [devops] Release prep 1217: changed only docs and pipeline plumbing
  (.github/workflows, README, CHANGELOG, TRY-IT; ARCHITECTURE.md and
  REFERENCES.md checked, no change needed).
  - Version: kept 0.1.0. The bump-if-not-newer rule does not fire:
    `git ls-remote --tags origin` printed nothing (the remote has no
    tags — no release was ever published), and the local `v0.1.0` tag
    is the `[solo]` session's unpushed placeholder (it points at
    cc77757, two commits behind HEAD then). GOAL.md ends this goal at
    version 0.1.0 ("Done means" + ACCEPTANCE M6, and checks/m6.sh
    pins the tree at 0.1.0), and the version lives in main.go (source,
    off-limits to me). Bumping the CHANGELOG to 0.2.0 would break the
    release chain the goal specifies: pushed tag v0.1.0 → workflow
    requires tag==tree version (0.1.0) → notes from the `[0.1.0]`
    section.
  - Suggested tag: `v0.1.0` (matches the version in main.go and the
    `[0.1.0]` CHANGELOG section). The existing local tag is stale
    (cc77757): re-point it at the final release commit
    (`git tag -f v0.1.0`) and push it — a person does the push; I never
    push or tag.
  - CI workflow: added the build cache (actions/cache@v4 for
    ~/.cache/go-build + ~/go/pkg/mod, keyed on go.sum) and a
    `./verify.sh` step; kept the named gofmt/go build/go vet/go
    test/headless steps (each passes on this tree today — all run
    locally: gofmt -l empty, go build/vet/test ok, verify.sh →
    `verify: OK`, headless level 1 + level 100 solutions → `solved`,
    `--moves d` → `not solved`, `--moves x` → one line, exit 1).
  - Release workflow: added a tag-matches-the-tree check
    (`sed -n 's/^var version = "\(.*\)"$/\1/p' main.go` == tag minus
    v), explicit GOOS=linux GOARCH=amd64, artifact named
    `qwenban-linux-amd64`, and a version sanity step; ran every step's
    local equivalent with GITHUB_REF_NAME=v0.1.0: tag==tree ok (0.1.0),
    ldflags build → `./qwenban --version` → `qwenban 0.1.0` (exit 0),
    awk CHANGELOG extraction → 24-line non-empty notes.md.
  - Both workflow files parse as YAML (python3 yaml.safe_load; steps
    listed as written). actionlint is not installed on this machine
    (`command -v actionlint` → nothing), so it was not run.
  - README: install now offers both paths (download `qwenban-
    linux-amd64` from GitHub Releases, or build from source); added the
    list-scrolls and resize-redraw behaviors. CHANGELOG [0.1.0] gained
    the install line; the rest of the section was accurate and kept.
    TRY-IT.md rewritten in place: every step from the recorded plays
    (evidence screens under .git/openloop-evidence/ux/1216-2336-First-
    play-a-fresh-tester/, named per step; NOTES.md [solo]/[ux] for the
    rest), covers all four "Success looks like" outcomes, and ends with
    how to quit. New steps I ran myself because no prior evidence
    covered them: level provenance
    (`diff <(sed -n '2,11p' levels/boxoban000.txt) <(./qwenban
    --headless --level 1 --moves '' | head -10)` → no differences; same
    for level 100 vs puzzle 99) and resize (private tmux window
    100x40→60x20: board and `Level 1/100  moves 0  pushes 0` still
    drawn whole). All four REFERENCES.md links still answer (fetched
    the pinned 000.txt, LICENSE and the Sokoban wiki; the wiki now
    redirects Level format → Puzzle format, same content).
  - Fresh clone proof (README alone, committed tree):
    `git clone . /tmp/opencode/qb-clone.FZyX` →
    `go build -o qwenban .` → `build: ok`;
    `./qwenban --version` → `qwenban 0.1.0`;
    `./qwenban --headless --level 1 --moves 'UUUUdddrUUUURdrUlULLLdR'`
    → last lines `##### ####` / `##########` / `solved`;
    `openloop play --size 100x40 -- ./qwenban` (list → Enter →
    `Level 1/100  moves 0  pushes 0` → q → ended): `play: 6 steps
    passed`.
