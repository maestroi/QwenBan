# NOTES

- [solo] 2026-12-16 — built the whole goal (qwenban 0.1.0) in one pass; code in 050ccf7, checks/CI/docs after.
  Verified (commands and real output):
  - `./verify.sh` → `verify.sh: OK` (gofmt -l empty, go vet, go build, go test all pass).
  - `go build -o qwenban .` then `./qwenban --version` → `0.1.0`; a build stamped `-ldflags "-X main.version=0.1.0"` also prints `0.1.0`.
  - Headless: `./qwenban --headless --level 1 --moves ''` → puzzle 0's 10 rows verbatim + `not solved`; `--moves 'UUUUdddrUUUURdrUlULLLdR'` → solved board + `solved`. The solution was found with a throwaway BFS solver in /tmp and cross-checked with an independent Python rules check (the repo's solutions URL 404s at the pinned commit).
  - All 100 levels: `sh checks/m4.sh` → `m4: OK (100 levels match the pinned Boxoban file row for row)` (curls the pinned URL, diffs every level against its puzzle).
  - TUI driven with `openloop play --size 100x40`: list → Down → Enter → level 2 → Esc → list → Up → Enter → level 1; first Up pushes (status `moves 1  pushes 1`), `u` reverts (`moves 0  pushes 0`), `r` restarts; the full 23-arrow solution shows `Solved in 23 moves, 15 pushes. Enter: next level`; `u` after solving → `Level 1/100  moves 22  pushes 14`; Right re-solves; Enter → `Level 2/100`; Esc → list; `q` → ended 0 and the screen is the pre-launch filler again (no TUI text left). WASD and wall-blocked moves tested on level 5; `--level 5` direct start tested. `sh checks/m2.sh` → `m2: OK` (30-step journey, plus two identical runs compared with `openloop look`: 100.0% agreement).
  - Bad input: `--level 0`, `--level 101`, `--level abc`, `--bogus`, bad move letter, `--headless` without level → one-line error, exit 1, no panic: `sh checks/m5.sh` → `m5: OK`. `sh checks/m1.sh`, `m3.sh`, `m6.sh` → OK.
  - Docs written from the real runs above: README (install/keys/flags/headless/source+licence), CHANGELOG 0.1.0, TRY-IT (12 steps, real output), CHECKS m1–m6.
  Could not:
  - Drive a mid-run terminal resize: `openloop play` has no resize step. Resize redraw (size poll + SIGWINCH) is implemented and code-reviewed only.
  - Play level 100 to its solved line in the TUI (no known solution for it); the after-100 → list branch is code-reviewed only.
  - Feed `openloop look` a real screenshot: it wants a PPM/PNG/GIF or a ▀ ▄ █ capture, while `openloop play`'s `screen FILE` saves plain text, so m2 renders each captured screen to half-block form (non-space = █) before comparing.
  - Exercise the release itself (push a `v*` tag → GitHub Release): loop rules forbid pushing tags; the workflow exists and m6 checks it and the stamped-version build locally.