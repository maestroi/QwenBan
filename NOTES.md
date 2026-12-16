# NOTES.md

- [solo] 2026-12-16 — built the whole game (repo was docs-only). Verified, with real outputs:
  - `go build -o /tmp/opencode/qb-bin/qwenban .` — clean; `go vet ./...`, `gofmt -l .` (empty), `go test ./...` — all packages ok; `./verify.sh` — "verify: OK".
  - M1: `--version` → `0.1.0`; `--level 101` → `qwenban: level 101 out of range 1-100`, exit 1; `--bogus` → `qwenban: unknown argument "--bogus"`, exit 1; no panics.
  - M2 (`openloop play --size 100x40 -- qwenban`, list): 11 steps passed — selection `> 1` → `> 4` with Down×3, `q` exits, post-quit screen identical to the pre-run filler (only the tmux filler `ls` timestamp differs between runs).
  - M3/M4 (`openloop play` on `--level 1`): solved with `wdWWWWsddwawaaadssdsssaWWWWawddd` (WASD form of the 32-move solution) → `Solved in 32 moves, 17 pushes. Enter: next level`; `u` → `moves 31  pushes 16`; `r` → `moves 0`; re-solve; Enter → `Level 2/100  moves 0  pushes 0`; 16 steps passed. Solved board shows all four boxes `*`.
  - Success criterion 1 (from the list, arrows only): 30 steps passed — Enter starts level 1, 32 arrow keys solve it, `u` → moves 31, Right re-pushes → solved line again; quit restores the screen.
  - M5: `--headless --level 1 --moves urUUUUdrrululllrddrdddlUUUUlurrr` → last line `solved`, exit 0; `--moves X` → one-line error, exit 1; `--moves d` → board byte-identical to puzzle 0, `not solved`, exit 0.
  - M6: headless board of every level 1–100 with no moves compared row-for-row against 000.txt at pinned commit 78011d8c (fetched fresh, identical to the vendored copy): 0 mismatches / 100.
  - M7: quit from a level leaves the terminal as found (screen capture = original filler); tmux `resize-window` 100x40→60x24 mid-game: board intact and redrawn, keys still counted (moves 1→2).
  - Esc from level → list, Esc from list → quit, W/S in list: 12 steps passed.
  - `openloop gate`: "gate: every acceptance check passes".
  - Not verified: the actual `v0.1.0` tag push and the published GitHub Release — pushing tags/releases is a person's job per the loop rules; `.github/workflows/release.yml` exists, its CHANGELOG-section extraction was run locally for 0.1.0 and prints the right section, and both workflow files parse as YAML. No real SSH terminal was used — `openloop play` (tmux) stood in for one.