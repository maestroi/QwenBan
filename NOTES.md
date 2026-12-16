# NOTES

- [solo] 2026-12-16 — built the whole game (M1–M5), all five checks green.

  Verified (commands and real output):
  - `./verify.sh` → `verify.sh: OK` (gofmt empty, `go vet`, `go build -o qwenban .`,
    `go test ./...`: main/levels/sokoban/tui all ok).
  - `openloop gate` → `gate: every acceptance check passes` (checks/m1.sh…m5.sh).
  - M1 `sh checks/m1.sh` → `m1: OK`: `--version` prints `dev`; `--level 0`,
    `--level 101`, `--level abc`, `--nope` each: one error line, exit 1, no panic.
  - M2 `sh checks/m2.sh` → `m2: OK`: `GOPROXY=off go test ./internal/levels/ -v` →
    `--- PASS: TestAllMatchPinnedBoxobanFile` and `--- PASS: TestLevelShape` — all 100
    embedded levels equal puzzles `; 0`–`; 99` of the vendored pinned 000.txt row for
    row (10×10, four `$`, four `.`); `internal/levels/LICENSE` is the Apache-2.0 text.
  - M3 `sh checks/m3.sh` → `play: 26 steps passed`, `m3: OK` (openloop play 100x40):
    list (`>   1` … `Enter play`) → Enter → `Level 1/100  moves 0  pushes 0`, board =
    puzzle 0 (`##########` … `#####@####`); Up → `moves 1  pushes 1`; u → `moves 0
    pushes 0`; r; Esc → list; level-1 solution `UUUUdddrUUUURdrUlULLLdR` typed as WASD →
    `Solved in 23 moves, 15 pushes. Enter: next level`; Enter → `Level 2/100  moves 0
    pushes 0`; q → `ended 0`, then `echo qwenban-terminal-ok` answered → terminal
    restored. Also `--level 100` direct → solution `rurrDrdLdDuuLUlDDlDldR` →
    `Solved in 22 moves, 9 pushes. Enter: next level` → Enter → list with `>` on 100;
    `--level 5` direct + S/S moves the selection to `>   7`.
  - Hand-found frame bug: frames ending in `\n` scrolled the screen a row and blank
    rows kept stale list text (`>   1`, `   12` on the play screen); fixed with
    per-line `\x1b[2K` + no trailing newline + cursor hidden while running. tmux
    capture before and after `resize-window` 100x40→60x20 now shows the clean full
    board (status line, 10 board rows, legend) — resize redraw verified by hand
    (openloop play has no resize step).
  - M4 `sh checks/m4.sh` → `m4: OK`: `--headless --level 1 --moves u` → 11 lines,
    row 7 `#####$$###`, row 8 `#####@ ###`, row 9 `##### ####`, last line
    `not solved`, exit 0; `--moves UUUUdddrUUUURdrUlULLLdR` → last line `solved`,
    exit 0; `--moves d` (into a wall) → board unchanged, `not solved`; `--moves x` →
    one error line, exit 1; `--level 101` → exit 1.
  - M5 `sh checks/m5.sh` → `m5: OK`: build stamped `-ldflags "-X main.version=0.1.0"`
    → `--version` prints `0.1.0`; ci.yml (push+PR: go build, go vet, go test ./...,
    gofmt -l empty, headless outcomes), release.yml (v* → linux amd64 + GitHub
    Release, CHANGELOG notes), CHANGELOG.md `## 0.1.0`, README (install, keys,
    headless, Boxoban source + Apache-2.0).

  Could not verify:
  - CI and the release on GitHub: no push or tag from here (a person merges;
    OpenLoop tags the merge) — release.yml is verified by inspection plus the local
    stamped build; the actual v* tag run is untested.
  - The level-1/level-100 solutions come from a throwaway BFS in /tmp (not
    committed, no solver ships); the game's own headless mode re-verifies both.
- [ux] First play 1216-1208 (fresh tester, blind; evidence .git/openloop-evidence/ux/1216-1208-First-play-a-fresh-tester/):
  `go build -o qwenban .` OK; `--version`→`dev`; `--help`→`qwenban: unknown flag "--help"` exit 1 (a first-timer tries --help first; GOAL only promises unknown-flag errors).
  play session 1 (24 steps, all passed): list shows 1-36, `>` moves with Down (02/03); Enter after 2 Downs→`Level 3/100` (correct); Right/Down/Left/Up/d/a/s/w→`moves 6  pushes 1` (2 blocked moves counted 0, 05); u+r→reset (06); Esc→list (07); q→ended 0, shell answers.
  play session 2 (146 steps): Down×40→`>  41`, Down×30→`>  71`, Up×70→`>  1` — list scrolls all the way, no sticking (08/09/10).
  play session 3 (49 steps): Enter→level 1; my throwaway-BFS line `uruuluurrudllddrddluuuurulldrddrurru` played with arrows → `Solved in 36 moves, 13 pushes. Enter: next level` (13); u→`moves 35  pushes 12` (14); Up→solved line again (15); Enter→`Level 2/100  moves 0` (16); q→ended 0.
  `--level 999`/`--bogus`/`--headless --moves z`→one-line errors, exit 1. Raw `script` recording: 1×`\e[2J` (entry only — no flicker), alt-screen enter+exit, cursor off/on; board rows all start at col 0, no staircase.
  Verdicts: M1 met (`dev` version, errors clean) — M2 met for level 1 vs vendored testdata (full 100 = `go test`, not run here) — M3 met — M4 met — M5 not tested here (resize/CI/release).
  Gaps ranked, none play-stopping: 1) `--help` errors instead of listing keys (later: devops README/TRY-IT item); 2) list shows 36 of 100 with no page/scroll hint; 3) `--version` prints `dev` until release-stamped (later: M5).
  No fix items filed: no `[x]` milestone in PLAN.md (PLAN-archive.md absent) and nothing stopped the play this increment tests.
- [devops] Release prep 1216-1225 — docs/manifest/workflows only; no source, tests or verify.sh touched; nothing pushed, no tag created.
  Suggested tag: **v0.1.0** (no `v*` tag exists yet — `git tag -l 'v*' --sort=-v:refname | head -1` is empty; VERSION file says 0.1.0; CHANGELOG's top section is 0.1.0, so it stays).
  What changed: README rewritten (install from Releases or source, every GOAL.md feature — list keys, board chars, status line, u/r after solved, solved line + Enter, --level/--version, one-line errors incl. no --help, headless, Boxoban source + Apache-2.0 — each with real output); CHANGELOG 0.1.0 section updated; TRY-IT.md written from the runs below + ux evidence (names 01/11/13≈/14≈/15≈/16); ARCHITECTURE.md stale "brand-new repo" line fixed; ci.yml now runs ./verify.sh (cached build) + headless outcomes — and fixes a real bug: `grep -qx not solved` was two args (pattern `not`, file `solved`) → CI would have gone red; quoted `'not solved'` now; release.yml adds a tag-vs-VERSION check (new VERSION file = 0.1.0).
  Ran locally (real output):
  - `./verify.sh` → `verify.sh: OK`; `sh checks/m1.sh m2 m4 m5` → each `OK` (m5 greps the new ci.yml/release.yml/README).
  - ci.yml headless step verbatim: `sh -c` with the four checks → PASS (`not solved`, `solved`, `not solved`, exit 1 on `x`).
  - release.yml steps: `GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=0.1.0" -o qwenban .` + `tar -czf qwenban-linux-amd64.tar.gz qwenban` → `./qwenban --version` → `0.1.0`; awk CHANGELOG extract for `## 0.1.0` → the section; tag check: `v0.1.0` vs VERSION(0.1.0) MATCH, `v0.2.0` rejected.
  - TUI (openloop play 100x40, 47 steps passed): list → Enter → `Level 1/100  moves 0  pushes 0` → arrows `↑↑↑↑↓↓↓→↑↑↑↑→↓→↑←↑←←←↓→` → `Solved in 23 moves, 15 pushes. Enter: next level` → `u` → `moves 22  pushes 14` → `→` → solved again → Enter → `Level 2/100` → Esc → q → `ended 0`, shell answered. NOTE: the arrow sequence above is the mechanical mapping of `UUUUdddrUUUURdrUlULLLdR` (my first two hand-typed attempts mis-mapped `UUUUR` and failed — the mapping, not the game, was wrong).
  - Resize (tmux, as NOTES M3 did): 100x40 → `resize-window` 60x20 → captured screen is the full clean board (status, 10 rows, legend), no stale text; `q` restores.
  - YAML: both workflows parse (python3 yaml); actionlint not installed.
  - REFERENCES.md: all four links answer HTTP 200 (curl) — none dropped.
  Fresh clone (README's own instructions, `git clone . $(mktemp -d)` at commit 5ad24fc):
  ```
  $ go build -o qwenban .        # no output, rc=0
  $ ./qwenban --version
  dev
  $ ./qwenban --headless --level 1 --moves u | tail -n 1
  not solved
  $ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n 1
  solved
  $ ./qwenban --level 0
  qwenban: level 0 out of range 1-100   (rc=1)
  $ GOPROXY=off go test ./internal/levels/ -v
  --- PASS: TestAllMatchPinnedBoxobanFile (0.00s)
  --- PASS: TestLevelShape (0.00s)
  $ go build -trimpath -ldflags "-s -w -X main.version=$(cat VERSION)" -o qwenban-rel . && ./qwenban-rel --version
  0.1.0
  $ ./verify.sh | tail -1
  verify.sh: OK
  ```
  Untestable from here (no push/tag): the GitHub Actions runs themselves (cache step, action-gh-release publish) and a real tag build; the commands they run are verified locally as above.
- [qa] PASS — release-prep increment (5ad24fc, c62815a): QA check → CHECK-OK; diff 98adcfab..HEAD is docs/workflows/VERSION only; no v* tag exists (author did not tag, correct). | ./verify.sh → "verify.sh: OK"; checks/m1,m2,m4,m5 → each "OK"; go test ./internal/levels/ -v → TestAllMatchPinnedBoxobanFile + TestLevelShape PASS (offline). | Every README/TRY-IT quote reproduced: --version→dev; --level 0/101→"out of range 1-100" rc=1; --nope, --headless-alone, --moves x → one-line errors rc=1; headless u→board+"not solved" rc=0; 23-move solution→"solved"; level 100 l→"not solved"; stamp build →0.1.0; awk extract→"## 0.1.0" section; tag v0.1.0 MATCH/v0.2.0 rejected; go1.27.0; all 4 REFERENCES links HTTP 200; ci.yml grep fix ('not solved' quoted) real. | TUI via openloop play 100x40, 45 steps rc=0: list→Enter→first ↑ "moves 1 pushes 1"→r reset→23 arrows→"Solved in 23 moves, 15 pushes. Enter: next level"→u→"moves 22 pushes 14" with board row "##  @$.  #" (exact TRY-IT step 7)→→ solved→Enter "Level 2/100"→Esc→q→ended; captured screens match TRY-IT steps 3-9 and evidence 01/11/13/16 (13-solved differs only by path, marked ≈). | tmux resize 100x40→60x20 (play has no resize step) → clean full board, no stale text; TRY-IT covers all four "Success looks like" outcomes, ends with Quit; evidence files 01-16 all exist. | Minor notes (not rejects): my first play script wrongly put `r` mid-solution and re-ran clean; one run-1 capture caught the solved status line mid-redraw (capture artifact — same binary, no source change; canonical status-line-1 layout confirmed by later run and evidence files); fresh-clone block not re-cloned but every quoted command passes on this tree.
- [ux] First play (fresh tester, blind; played before reading notes): `go build -o qwenban .` OK; `--help` -> `qwenban: unknown flag "--help"` rc=1 (README documents none; the on-screen legend lists every key); no args -> list 1-100 + `Enter play arrows/W/S move q quit`, level 1 already `✓ best 23 moves` (marks survive earlier runs); Enter -> Level 1; `h` -> `hint: push the box at row 8, column 6 up` + `&` on the board; Down x2 into the wall -> `moves 0` (no-op, correct); Esc -> list; q -> ended rc=0, shell answered.
- [ux] `./qwenban solve /tmp/opencode/wiki.xsb` -> `R` rc=0; missing file -> one-line error rc=1; `./qwenban play /tmp/opencode/wiki.xsb` -> list titled `qwenban - wiki.xsb`, Enter -> Level 1/1, `key Right` (the printed solution) -> `Solved in 1 moves, 1 pushes. Enter: next level`; Enter -> back to the list; `✓ best 1 moves` kept. Built-in level 1 by arrow keys (23 moves) -> `Solved in 23 moves, 15 pushes. Enter: next level` (matches README); `u` after Up -> `moves 0` (undo works). Level 2's board (5 content rows + wall padding) matches the pinned upstream puzzle `; 1` row for row (curl of the Boxoban file). No flicker: one `\e[2J` on entry only (alt screen); built-in list scrolls (Down x35 -> viewport 19+); 7 openloop play sessions all rc=0.
- [ux] Verdicts: M1 met (play/undo, one-line errors, clean quit, whole screen owned), M2 met (solve -> R exit 0, no-solution/missing-file errors). Observed for later items: hint works from the start (M4 scope), progress marks persist (M6 scope). Gaps ranked: (1) a small file's level list draws nonexistent levels `-34`...`0` around `> 1` — confirmed twice (fresh start, and again after Up/Enter; selection clamps to 1 and Enter plays fine, so it confuses but does not block this increment's play) — later: M5 ("numbered from 1"); (2) `Solved in 1 moves, 1 pushes` — singular/plural reads sloppy; cosmetic, no reference promises the singular form; (3) no `--help` — documented, and the on-screen legend covers the keys.
- [ux] Evidence: .git/openloop-evidence/ux/M3-1216-1335-First-play-a-fresh-tester/01-16 (numbered screens); raw pty recording kept in /tmp/opencode only. No fix items filed: the top gap is unchecked M5's scope; nothing blocks the first play, which succeeded end to end.
- [checks] m8 item (2317a93): m8.sh runs the workflows' OWN steps — awk extracts each `run: |` block from ci.yml/release.yml verbatim (tag-vs-VERSION with GITHUB_REF_NAME=v0.2.0 pass / v9.9.9 rejected rc=1; CHANGELOG-notes extraction; ci.yml solver outcome replaying both vendored sets in a fresh clone), plus stamped `--version` == VERSION, top CHANGELOG section == VERSION, no committed binary. Can fail: tampered clone (VERSION=0.3.0) → "FAIL: VERSION is '0.3.0', want 0.2.0" rc=1. CHECKS.md still held the stale goal-1 m1–m5 list; rewritten to m1–m8. Re-ran the rest: m1,m2,m3,m4,m6,m7 each OK; `./verify.sh` OK; item check `for i in 1..8 test -s checks/m$i.sh` OK.
- [qa] QA-PASS | - `sh -c 'for i in 1..8; do test -s checks/m$i.sh; done'` → item-check: OK; `./verify.sh` → "verify.sh: OK" rc=0. | - Ran all eight: m1–m8 each print OK rc=0 (m3 solves+replays 20 Boxoban puzzles; m4/m5/m6 drive the TUI via openloop play: 85/12/6 steps). | - m8.sh is real, not vacuous: extract() output for "solver outcome" and "Tag matches VERSION" is non-empty (workflow step names exist); tampered clone (VERSION=0.3.0 in /tmp clone) → "FAIL: VERSION is '0.3.0', want 0.2.0" rc=1, exactly as NOTES claim; no v* tag, main repo clean. | - M8 local proof holds: CHANGELOG top "## 0.2.0" == VERSION; release.yml builds linux amd64; ci.yml solver outcome covers both sets (000, hard-000); README covers solver/hints/own-files/progress; CHECKS.md lists m1–m8 (old m1–m5 moved to checks/legacy/). | - Minor (not a reject): NOTES says re-ran "m1,m2,m3,m4,m6,m7" omitting m5 from the enumeration; all pass anyway.
- [ux] Play with hints (fresh tester, blind; played before reading notes): `go build -o qwenban .`; no args → list with keys on screen (level 1 already `✓ best 23 moves` — marks survived earlier runs); `--help` → `qwenban: unknown flag "--help"` rc=1 (README documents none; the legend line lists every key). openloop play 100x40, 3 sessions all rc=0 (16/18→21 steps): level 1 `h` → `hint: push the box at row 8, column 6 up` + `&` marker (matches README); after my own pushes `h` recomputes from the current position (`row 7, column 6 up`, later `row 3, column 8 right`); a wrong push (3×Up then walk around and push the box back down) seals the bottom-right pocket → `no solution from here: u undo, r restart` — verified correct: `./qwenban solve` on that exact position prints `no solution` rc=1 and my throwaway exhaustive BFS (/tmp/opencode/check.py, sound corner pruning) agrees; my manual plan was wrong ((6,6)+(7,7) seal the pocket, the box can never be pushed up); a wrong-but-solvable push (6×Up, Right, Up, Left) → `h` still leads: `hint: push the box at row 2, column 5 right`; `u` clears the hint back to the status line; Esc → list; q → ended rc=0, shell answered. Flicker: `script -q -c './qwenban --level 1'` recording → one `\e[2J` (entry only), alt screen entered once, 472 B raw over ~3 s of keys.
- [ux] Verdicts: M4 met — hint marks the box and names the push (rows/cols from 1), works after the player's own moves, still leads after a solvable wrong push, and the unsolvable-position message is truthful (two independent solvers agree); following hints all the way to `Solved` not re-run here (m4.sh's 85-step check covers it, NOTES logs it green). No fix items: nothing stops this increment's play. Ranked gaps: (1) no `--help` — documented in README and the on-screen legend lists the keys, cosmetic; (2) `Solved in 1 moves` plural (seen in the earlier play block, not this increment). Evidence: .git/openloop-evidence/ux/M5-1216-1345-Play-with-hints-a-fresh/01–14 (numbered screens); raw pty recording kept in /tmp/opencode only.
- [ux] Own files and progress (fresh tester, blind; played before reading notes): built `go build -o qwenban .`; `--help` and `-h` → `qwenban: unknown flag` rc=1 (no usage anywhere; README shows flags only by example, the in-level legend line lists the keys). My own 2-level file (wiki `#####` example + a 7×5 room): openloop play 100x40, 4 sessions all rc=0 — list titled `qwenban - mine.xsb`, Enter → Level 1/2, Right → `Solved in 1 moves, 1 pushes. Enter: next level`; q → ended rc=0, shell answered; restart → list shows `>   1  ✓ best 1 moves` (marks survive; per-file JSON under ~/.local/share/qwenban/); level 2 solved the same; Esc → list → q clean; a `; N`-titled file lists and plays the same (evidence 07); empty file → `qwenban: empty.xsb: no levels in file` rc=1, missing file → one-line error rc=1 (M7 scope, looks clean); flicker: recording shows one `\e[2J` on entry only, alt screen.
- [ux] Verdicts: M5 met except "numbered from 1" — the list of a small own file draws phantom levels `-33`…`0` above `> 1` (seen in two fresh starts; selection clamps to 1 and Enter plays fine, so it confuses but does not block); M6 met (✓ + `best N moves` survive a restart); this increment's play met. Gaps ranked: (1) phantom negative level numbers in an own-file list — M5 is closed, fix item filed (check run once: rc=1 today, fails on `absent "  -1"`); (2) no `--help`/`-h` usage — a first-time person's reflex, undocumented, on-screen legend covers the keys; (3) `Solved in 1 moves` / `best 1 moves` plural — GOAL's own format is `best N moves`, cosmetic; (4) bad-file errors already one-line rc=1 — later: M7.
- [ux] Evidence: .git/openloop-evidence/ux/M7-1216-1355-Own-files-and-progress-a/01–07 (numbered screens, all <1 KB); raw pty recording kept in /tmp/opencode/ux7 only.
- [fix] Phantom levels (89a1488): renderList clamped window start to total-pageSize (negative when a file has fewer levels than the page) → drew -33…0 above level 1; now clamps only when the list overflows. Red-first unit test internal/tui/renderlist_test.go (failed on old code: "phantom negative level \"  -1\" drawn"). Item check: `go build -o qwenban . && printf '#####\n#@$.#\n#####\n' >/tmp/qbux-fix.xsb && printf 'wait qwenban\nabsent "  -1"\nkey q\nended\n' | openloop play --size 100x40 -- ./qwenban play /tmp/qbux-fix.xsb` → "play: 4 steps passed" rc=0; ./verify.sh OK; gofmt/vet clean.
- [qa] QA-PASS — phantom-levels fix (89a1488): `./verify.sh` → "verify.sh: OK" rc=0 (gofmt/vet/build/test; all internal/tui tests PASS). | Item check verbatim (`openloop play --size 100x40 -- ./qwenban play /tmp/qbux-fix.xsb`, 1-level file) → "play: 4 steps passed" rc=0; `absent "  -1"` holds. | 2-level own file via openloop play 100x40: list screen shows only `>   1` / `    2` (no phantoms), Enter → `Level 1/2` board = file rows, Right → `Solved in 1 moves, 1 pushes`, q → ended rc=0 (8 steps); Down×3 clamps at 2. | Built-in list unchanged: Down×40 → viewport 23…58, Down×99 → 65…100 with `> 100`, 0 phantom negatives, rc=0 both — overflow clamp still correct. | Red-first is real: /tmp copy with tui.go reverted to 89a1488^ → TestRenderListSmallFileOnlyRealLevels FAILS ("phantom negative level \"   -1\" drawn"); passes on HEAD. `sh checks/m5.sh`, `sh checks/m6.sh` → OK. | Notes (not rejects): my own first scripts had slips (extra q after exit, a merged step, binary removed by verify.sh's `rm -f` mid-QA) — all re-run clean; `Solved in 1 moves` plural is pre-existing cosmetic, out of this increment's scope.
- [ux] Re-check of the 2-level own file (fresh tester, blind; played before reading notes): own 2-level file (wiki `#####` example + 7×5 room), fresh XDG_DATA_HOME; openloop play 100x40, 21 steps rc=0 — list `qwenban - mine.xsb` shows only `> 1` / `2` (no phantom -33…0, the fix holds), Enter → `Level 1/2`, Right → `Solved in 1 moves, 1 pushes`, Enter → `Level 2/2`, Down Down Right → `Solved in 3 moves`, Enter → list `✓ best 1 moves` + `✓ best 3 moves`; q → ended rc=0, shell answered. Restart same XDG, 4 steps rc=0 → both ✓ marks persist. No args → built-in list 1-100, q rc=0; `--help` → one-line `unknown flag` rc=1 (README documents none, legend lists keys). Flicker: raw recording one `\e[2J` on entry only (alt screen once).
- [ux] Verdict: this re-check met — M5 "numbered from 1" holds in play, M6 marks survive restart, rc=0 throughout. No new gaps seen; no fix items filed. Evidence: .git/openloop-evidence/ux/M7-1216-1404-re-check-a-fresh-tester/01–08 (all text, <1 KB); raw pty recording kept in /tmp/opencode/raw.txt only.
- [devops] Release prep (goal 2), 1216-1417 — docs/manifest only; no source, tests or verify.sh touched; nothing pushed, no tag created.
  Suggested tag: **v0.2.0** — no `v*` tag exists yet (`git tag -l 'v*' --sort=-v:refname | head -1` is empty), VERSION says 0.2.0 and the CHANGELOG's top section is `## 0.2.0` (item check `grep -q "^## $(cat VERSION)" CHANGELOG.md` passes), so 0.2.0 is newer than the last release and stays; a person merges, OpenLoop tags the merge.
  What changed: TRY-IT.md rewritten for this goal — every step from checks m1–m8 and the play evidence (M3-1216-1335, M5-1216-1345, M7-1216-1355, M7-1216-1404 named), covering all four "Success looks like" outcomes, ending with Quit; it is committed after GOAL.md (4ecc3d0), the old file being goal-1's and predating it. ARCHITECTURE.md now matches the code: six packages (+ levelset, solver, progress), the `solve FILE`/`play FILE` commands and flags, `Run(set *levelset.Set, startLevel int)`, the new API sketch and test list. README: release example 0.2.0; the hard-puzzle solve block now shows how to make hard0.xsb from the vendored testdata (reproducible from a fresh clone — re-ran: same solution, real 0m0.005s); the TRY-IT pointer reworded — every other README quote re-run in a fresh clone and real. CHANGELOG unchanged (`## 0.2.0` already lists this goal's user-facing changes). Workflows unchanged and verified (M8's local proof stands).
  Ran locally (real output):
  - `./verify.sh` → `verify.sh: OK`; `sh checks/m1.sh … checks/m8.sh` → each `mN: OK` rc=0 (m4 85 play steps, m5 2×12, m6 12+6; m8 runs the workflows' own steps in a fresh clone: tag-vs-VERSION v0.2.0 MATCH / v9.9.9 rejected, CHANGELOG-notes awk, ci.yml solver outcome replaying both sets).
  - YAML: both workflows parse (`python3 -c "import yaml; yaml.safe_load(...)"`); actionlint not installed (`command -v actionlint` empty).
  - REFERENCES.md: all four links answer HTTP 200 (curl) — none dropped.
  Fresh clone (README's own instructions, `git clone . $(mktemp -d)` at d826a0f):
  ```
  $ go build -o qwenban .        # no output, rc=0
  $ ./qwenban --version
  dev
  $ ./qwenban --headless --level 1 --moves u | tail -n 1
  not solved
  $ ./qwenban --headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR | tail -n 1
  solved
  $ ./qwenban --level 0
  qwenban: level 0 out of range 1-100   (rc=1)
  $ GOPROXY=off go test ./internal/levels/ -v
  --- PASS: TestAllMatchPinnedBoxobanFile (0.00s)
  --- PASS: TestLevelShape (0.00s)
  $ go build -trimpath -ldflags "-s -w -X main.version=$(cat VERSION)" -o qwenban-rel . && ./qwenban-rel --version
  0.2.0
  ```
  Also in the clone, every README/TRY-IT shell quote re-run: `solve wiki.xsb` → `R` (rc 0), `dead.xsb` → `no solution` (rc 1); empty/open/mismatch.xsb → the three one-line errors (rc 1); the first-ten loop over both vendored sets → 20 solves, every replay ends `solved` (e.g. unfiltered p00 `UUUruuuRlddrUUddldlUUruLLdrddddrUUU`, hard p00 `UUddLLrruu…uuurD`). TUI via openloop play 100x40 (all rc=0, screens captured): list → Enter → level 1 → `h` → `hint: push the box at row 8, column 6 up` + `#####& ###` → r → 23 WASD keys → `Solved in 23 moves, 15 pushes. Enter: next level` → u → `moves 22  pushes 14` → d → solved again → Enter → `Level 2/100` → Esc → `✓ best 23 moves` → q; restart with the same XDG_DATA_HOME → the mark is still there; room.xsb (20×10, eight boxes, `; 0` header) → the solver's keys → `Solved in 58 moves, 8 pushes`; `wwwwwwswdwaa` then `h` → `no solution from here: u undo, r restart`.
  Untestable from here (no push/tag): the GitHub Actions runs themselves (cache step, action-gh-release publish) and a real tag build; the commands they run are verified locally as above.
- [qa] QA-PASS — release-prep increment (58099db, docs-only: README/ARCHITECTURE/TRY-IT/NOTES). | `./verify.sh` → "verify.sh: OK"; `sh checks/m1.sh`…`m8.sh` → all OK (M1–M8 met by real output). | Item check `grep -q "^## $(cat VERSION)" CHANGELOG.md` passes (0.2.0 > no last release; `git tag -l 'v*'` empty, nothing pushed/tagged). README quotes re-run: hard0 solve → `UUdd…uuurD` in 0m0.004s (README says 0.005s, jitter only), wiki → `R` rc0, dead → `no solution` rc1, empty/open/box≠goal → one-line errors rc1, `--level 0`/`--nope` rc1, headless `solved`, stamped build → `0.2.0`; ARCHITECTURE matches code (6 packages incl. levelset/solver/progress, `Run(set *levelset.Set, startLevel int)`, API symbols present); TRY-IT cites checks + evidence files that exist (hint line in M5…/06-hint-fresh.txt). | TUI exercised as a user via openloop play 100x40, fresh XDG: list → Enter → `h` → `hint: push the box at row 8, column 6 up` + `&` mark → typed 23 keys → `Solved in 23 moves, 15 pushes` → u/d → Level 2 → q: 20 steps rc=0, no phantom `-1`; restart same XDG → `✓ best 23 moves` persists (rc=0); `play mine.xsb` → title `qwenban - mine.xsb`, Level 1/1, Right → solved, q (rc=0). No input/timing changes in this increment (docs-only diff), so no scenario re-runs beyond the above.
