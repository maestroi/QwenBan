<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Repo toolchain (qwenban)

- Language: **Go**, per GOAL.md ("Go 1.27, standard library only, plus `golang.org/x/term` if needed"). Installed: `go1.27.0 linux/amd64` at `/usr/local/go/bin/go`. `GOTOOLCHAIN=auto`, `GOPROXY=https://proxy.golang.org,direct` (network reachable).
- State as of this note: **repo has no code yet** — no `go.mod`, no `.go` files. The first increment creates the module. `golang.org/x/term` (v0.36.0/v0.49.0) is already in the module cache if raw terminal mode needs it.
- Build: `go build -o qwenban .` at the repo root (GOAL.md's command; main package at root). `go build ./...` compiles everything without leaving a binary behind.
- Tests: `go test ./...` (stdlib `testing`; no tests exist yet — it exits 0 printing "no test files").
- Lint/format: `go vet ./...` and `gofmt -l .` (must print nothing). No other linter configured; `gofmt` ships with Go, so lint is free.
- Run: `./qwenban` (level list), `./qwenban --level N`, `./qwenban --version`, `./qwenban --headless --level N --moves <moves>` per GOAL.md.
- Gotchas:
  - Never commit the `qwenban` binary or any build output (GOAL.md constraint); build to a temp dir when checking links.
  - `go test ./...` needs no network as long as dependencies are in the module cache; a new `require` will be fetched from proxy.golang.org (works here).
  - GOAL.md's acceptance checks (headless "solved/not solved" outcome, level-vs-Boxoban compares) are the plan items' checks, deliberately **not** in verify.sh.

## verify.sh (the gate)

`./verify.sh` runs only the repo's own checks, and exits 0 when there is nothing to check yet (pre-code increments):

1. no `go.mod` → pass with a note;
2. `gofmt -l .` empty → fail listing offenders;
3. `go vet ./...`;
4. `go build ./...`;
5. `go build -o <temp>/qwenban .` (proves the goal's build command links), then the temp binary is deleted;
6. `go test ./...`.

Every later increment must pass it unchanged; acceptance checks go in the items, not here.
