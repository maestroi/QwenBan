<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo tools: qwenban (Go Sokoban TUI)

State: the game is built. Go module `qwenban` (go 1.27.0, requires
golang.org/x/term v0.49.0 from the module cache); `main.go` + packages
`game` (rules), `levels` (embedded Boxoban puzzles 0–99 + Apache-2.0
LICENSE), `tui` (list, board, raw mode, resize).

- Language/toolchain: Go, stdlib only plus `golang.org/x/term` (GOAL.md constraint). Installed: go1.27.0 linux/amd64 at `/usr/local/go/bin/go`; `GOTOOLCHAIN=auto`, so a `go 1.27.x` directive in go.mod resolves to the installed toolchain.
- Build: `go build -o qwenban .` at the repo root (GOAL.md's command). verify.sh uses `go build ./...` instead, which compiles without writing a binary into the tree; `/qwenban` is git-ignored.
- Tests: `go test ./...` (stdlib `testing`; game and levels have tests).
- Lint/format: `go vet ./...`, and `gofmt -l .` must print nothing. CI (GOAL.md "Done means") runs exactly: go build, go vet, go test ./..., gofmt -l empty, plus headless outcomes; see .github/workflows/ci.yml. Release on `v*` tags: .github/workflows/release.yml.
- Dependencies: `GOPROXY=https://proxy.golang.org,direct`, `GOPATH=/home/openloop/go`. `golang.org/x/term` v0.49.0 (+ x/sys v0.51.0) are in the local module cache, so the build works offline.
- Running it: `./qwenban` opens the level list (arrows/W-S, Enter, q/Esc); in a level arrows/WASD move, `u` undo, `r` restart, Esc list, q quit. `--level N` jumps straight in; `--version` prints the version; `--headless --level N --moves lURD...` prints the final board and `solved`/`not solved` (level 1 solution: `UUUUdddrUUUURdrUlULLLdR`, 23 moves 15 pushes; level 100: `rurrDrdLdDuuLUlDDlDldR`, 22 moves 9 pushes).
- Gotchas:
  - `.gitignore` ignores `/qwenban`; GOAL.md forbids committing build output — build into /tmp for ad-hoc runs.
  - The TUI (level list, arrow keys, alternate screen) can't be exercised by `go test`; scripted checks live in `checks/m*.sh` (see CHECKS.md) via `--headless` and `openloop play`.
  - Levels: `levels/boxoban000.txt` is the first 100 puzzles (1200 lines) of the pinned Boxoban `unfiltered/test/000.txt`, `go:embed`ed; the file is Apache-2.0, its LICENSE ships at `levels/LICENSE` and is named in the README.
  - On level 1 the player's only free start direction is up (a push); left/right/down are walls — handy for blocked-move demos.
