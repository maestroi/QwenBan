# Tools

## Stack (detected from GOAL.md; repo is docs-only so far — no code yet)
- Language: Go, module at repo root (binary name `qwenban`). Standard library only, plus `golang.org/x/term` for raw terminal mode if needed.
- Toolchain: go1.27.0 linux/amd64 (`/usr/local/go/bin/go`, `gofmt` alongside). GOAL.md pins Go 1.27 — matches.
- Build: `go build -o qwenban .` at the repo root (GOAL.md's own command).
- Test runner: `go test ./...` (plain `go test`; exits 0 with "no test files" when none exist yet).
- Lint/format: `go vet ./...` and `gofmt -l .` — CI requires `gofmt -l` output to be empty. No other linters configured.
- Run it: `./qwenban` (level list), `./qwenban --level N`, `./qwenban --version`, and the headless mode `./qwenban --headless --level N --moves <moves>` (GOAL.md success criterion 3).

## Gotchas
- No `go.mod` yet. Until the first increment adds one, `go build`/`go test` fail with "directory prefix . does not contain main module"; verify.sh skips Go checks in that state.
- `go build ./...` writes the `qwenban` executable into the current directory. Never leave it in the tree (GOAL.md: never commit build output); verify.sh builds with `-o` into a temp dir and cleans up. `.gitignore` does not list `qwenban` — keep build artifacts out by using `-o`.
- `golang.org/x/term` would need module downloads via GOPROXY (`https://proxy.golang.org,direct`) — first build with it needs network. Plain stdlib builds do not.
- Terminal UI needs a real TTY; headless mode is the way to check logic without one. OpenLoop's `openloop play` helper drives the TUI for acceptance checks (see block below).

<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->
