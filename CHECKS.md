# CHECKS — qwenban 0.2.0

Ground-truth checks that pass right now (2026-12-15, 4th lead run: M1–M7 all green on
one run each; m8–m10 red on unimplemented features and not listed). Exit 0 = pass.

- **verify-gate** (M1): `sh verify.sh` — prints `verify: OK`; now the real gate
  (gofmt, go vet, build-to-temp, go test ./...) since the Go sources are on this branch.
- **m1** (M1): `sh checks/m1.sh` — the full milestone check: go build, verify: OK,
  `--version` prints `qwenban <semver>`, the root `qwenban` binary is untracked, and
  the TUI lists the numbered built-in levels and plays one (move, undo, restart, quit).
  Seen failing before the merge (`M1 FAIL: go build`).
- **boxoban-inputs** (M4, M5): `sh -c 'for f in README.md unfiltered/test/000.txt hard/000.txt; do curl -fsS https://raw.githubusercontent.com/google-deepmind/boxoban-levels/78011d8c86ad423bfb2e1005012393b4c3c24409/$f | head -2 || exit 1; done'` — the pinned Boxoban files are reachable and in the right format ("# Boxoban" README, `; 0` headers, `##########` wall rows).
- **solve-wiki** (M2): `go test -run 'TestSolve|TestParseLevels' .` — the M2 unit tests: the Wiki example parses to one trimmed level, `Solve` returns the documented push `R` (ACCEPTANCE.md M2, hand-derived there), the CLI path prints it with exit 0, and a corner-frozen box reports no solution. Seen red on the pre-implementation stubs (`ok=false` / not-implemented errors).
- **m2** (M2): `sh checks/m2.sh` — the CLI end to end: `solve` on the Wiki example file prints `R`, exit 0.
- **m4** (M4): `sh checks/m4.sh` — the first ten unfiltered Boxoban puzzles each solve exit 0 within 30s, 10-row splits, solution non-empty `lurd` letters. (M4a's weaker `grep -q .`-only check was merged into this one, 2026-12-15.)
- **m5** (M5): `sh checks/m5.sh` — same assertions for the first ten hard Boxoban puzzles ("seconds, not minutes" = the 30s bound).
  Weakness note: m4/m5 alone prove speed and letter shape, not that a printed solution is correct —
  replay correctness is owned by m6 (green 2026-12-15: every solution of both sets replays to `solved`),
  so read m4/m5 green together with m6, not alone.
- **m3** (M3): `sh checks/m3.sh` — empty file, level not closed by walls, and box≠goal files each give a one-line error naming file and level, exit 1, via both `solve` and `play`, never a panic. Seen failing before the fix (`M3 FAIL: solve empty.xsb error does not name the level`); unit twin in `xsb_m3_test.go` (`go test -run TestM3 .`).
- **m6** (M6): `sh checks/m6.sh` — every printed solution replays to a last line of exactly `solved` through the rules engine: the Wiki example, the first ten unfiltered and ten hard Boxoban puzzles via `--headless --file FILE --moves SOL`, and built-in levels 1–10 via `--headless --level N --moves SOL`. Seen failing before the fix (`M6 FAIL: replay .../wiki.xsb exit 1: unknown flag: --file`); unit twin in `headless_m6_file_test.go` (`go test -run TestM6HeadlessFile .`).
- **m7** (M7): `sh checks/m7.sh` — `h` in play shows `hint: push the box at row R, column C <dir>` (R,C from 1) verified against the level text and the first push of the solver's own solution (independent awk simulation), the hint still leads after a push, is identical after undo, and a one-key corner-dead push (level 22, Right) shows `no solution from here: u undo, r restart`. Seen failing before the feature (`M7 FAIL: no hint line on fresh level 1` on a pre-fix worktree); the script itself carried three bugs fixed in the same increment (missing `play` subcommand ×2 — the known invocation bug; the awk printed player row+1/col+1, `9 7`, instead of the box position `8 6`; the comparison lacked ", column"). Unit twin in `hint_m7_test.go` (`go test -run 'TestM7Hint|TestM7ParseKeyH' .`).

- **picker** (fix): `sh checks/picker.sh` — on a short 60x20 screen the built-in level list opens at level 1 with a visible `> ` cursor (the list frame fits the screen height, not a frozen 30-row window) and Down changes the screen (selection moves). Seen failing before the fix (`picker FAIL: level 1 not visible on open (window frozen?)`); unit twins in `tui_picker_fix_test.go` (`go test -run TestPicker .`).
- **drain** (fix): `go test -run TestEventLoopDrain .` — one stdin read holding several complete arrow sequences applies every sequence before the next draw: two Downs move the selection twice, and one read with all 23 arrows of level 1's solution ends solved with exactly 23 moves / 15 pushes (ground truth: `--headless --level 1 --moves UUUUdddrUUUURdrUlULLLdR` → `solved`, cross-checked against an independent Python trace, NOTES.md 2026-12-15). Seen red on the pre-fix code (`--- FAIL: TestEventLoopDrain`, only the first sequence applied); twin in `tui_drain_test.go`, plan check `go test -v -run TestEventLoopDrain . 2>&1 | grep -q 'PASS: TestEventLoopDrain' && sh checks/m1.sh`.

- **idle** (fix): `sh checks/idle.sh` — after opening level 1 the event loop keeps applying move keys after idle: 1s pause, Up → exact `Level 1/100  moves 1`, pause, Right → `moves 2` (both legal there — headless `--moves u`/`ur` change the board; Right from level 1's *start* is wall-blocked and by rule leaves counters untouched), pause, q exits 0. The QA "move keys dead after pause" report was a misdiagnosis (all dead presses were blocked Right/d); this check pins the real property. Seen failing on deliberately wrong input: first key blocked (`IDLE FAIL` at the wait) and wrong expectation `moves 3` (`IDLE FAIL`); evidence `.git/openloop-evidence/idle.txt`.

Note: the pre-M1 `committed-binary` check (`./qwenban --version` on the tracked root
binary) is gone — M1 untracked that binary (GOAL.md: never commit binaries); the
version is now proven by the fresh build inside checks/m1.sh instead.
