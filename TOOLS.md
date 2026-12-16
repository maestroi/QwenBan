<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

# qwenban tooling

Repo state: fresh Go project, no sources and no `go.mod` yet. GOAL.md pins **Go 1.27**, built with `go build -o qwenban .` at the repo root; standard library only, plus `golang.org/x/term` if needed for raw terminal mode.

## Commands

- Toolchain: `go` 1.27.0 linux/amd64 at `/usr/local/go/bin` (on PATH); `gofmt` next to it. GOPATH `/home/openloop/go`.
- Build: `go build -o qwenban .` (repo root; writes `./qwenban`).
- Vet: `go vet ./...`
- Test: `go test ./...`
- Format check: `gofmt -l .` — must print nothing.
- Module: none yet; the first code increment should `go mod init` (GOAL.md does not pin a module path).
- Gate: `./verify.sh` (sh, `set -e`) — runs gofmt/vet/test/build only when `.go` files exist, so it passes on the empty repo and gates every later increment.

## Gotchas

- `gofmt -l` exits 0 even when files are unformatted; verify.sh fails on non-empty output, not on the exit code.
- `go build ./...` drops a `./qwenban` binary in the repo root when exactly one main package matches; .gitignore does NOT cover it (it only lists `*.exe` and similar) — verify.sh removes it; never commit it.
- No network fetches in verify.sh: the Boxoban levels (pinned URL in REFERENCES.md) must be committed to the repo (e.g. `go:embed`) so tests/build work offline. The file is Apache-2.0; ship its LICENSE next to the levels.
- Headless mode (`--headless --level N --moves ...`) and TUI acceptance checks are goal-acceptance, not repo self-checks — they belong to plan items / CHECKS.md, not verify.sh. For TUI checks use `openloop play`.
- Go 1.27 defaults to modules; `go vet`/`go test` fail without a `go.mod` — correct behavior, fix by initializing the module.
