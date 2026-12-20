<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

# Tools

State as bootstrapped (2026-12-20): the repo is empty of code — no `go.mod`,
no `*.go` files, no tests, no CI workflow, no `README`/`CHANGELOG` yet. Only
`GOAL.md`, `REFERENCES.md`, `.gitignore`, and the OpenLoop block above. The
stack below is what `GOAL.md` prescribes; the "Intended" commands become real
only once the first increment adds a module and source.

## Language / runtime

- Go **1.27** (required by `GOAL.md`). Installed here: `go version` →
  `go1.27.0 linux/amd64` at `/usr/local/go/bin/go`, with `gofmt` alongside.
- Standard library only, plus `golang.org/x/term` for raw terminal mode if
  needed. `golang.org/x/term` versions (v0.30.0, v0.36.0, v0.49.0) are
  already in the local module cache (`GOPATH=/home/openloop/go`); `GOPROXY`
  is the default `https://proxy.golang.org,direct`. If `go.mod` is created
  with a `go 1.27` directive, the toolchain enforces the version — no
  separate version gate is needed in `verify.sh`.

## Build

- Intended, from the repo root: `go build -o qwenban .`
  Produces the `qwenban` binary in the repo root.
- Gotcha: `go build ./...` (without `-o`) leaves a built executable named
  after the directory in the current directory, instead of discarding it.
  `verify.sh` therefore builds the root package to a temp file
  (`go build -o "$tmp/qwenban" .`) rather than leaving a binary behind.
- Gotcha: `.gitignore` does not yet ignore a `qwenban` binary (only generic
  `*.exe`/`*.o`/etc.). `GOAL.md` says never commit build output — add
  `qwenban` to `.gitignore` when the first build is committed.

## Run (intended, not yet implemented)

- `./qwenban` — level list (1–100), then play a level.
- `./qwenban --level N` — start level N directly (1–100).
- `./qwenban --version` — print the version.
- `./qwenban --headless --level N --moves <moves>` — play moves headlessly,
  print the final board, last line `solved` / `not solved`.
- Invalid level or unknown flag: one-line error, exit code 1, never a panic.
- No terminal is available for the interactive UI in headless checks; use
  the `openloop play` helper (block above) for terminal-driven checks.

## Test

- `go test ./...` — the repo's own test suite (none yet; with source but no
  test files Go reports `? ... [no test files]` and still exits 0).
- No other test runner. Acceptance checks for the goal (headless outcomes on
  specific levels, level fidelity vs. Boxoban, terminal restore/resize) are
  *not* part of `verify.sh` — they belong to the plan items / gate, per the
  bootstrap instructions, since they fail until the last milestone.

## Lint / format

- `go vet ./...` — the lint step (stdlib only).
- `gofmt -l .` must print nothing; fix with `gofmt -w .`.
  Gotcha: `gofmt -l` exits 0 even when it lists unformatted files, so the
  check must test its *output* for emptiness — `verify.sh` does this.
- No `golangci-lint`, `staticcheck`, or other linter is installed.

## CI (intended, not yet present)

`GOAL.md` "Done means": GitHub Actions on push and pull request running
`go build`, `go vet`, `go test ./...`, `gofmt -l` empty, plus headless
checks on a few levels. `verify.sh` mirrors the first four (the repo's own
checks) and deliberately omits the headless acceptance checks.

## Gate

- `./verify.sh` — POSIX `sh`, `set -e`; runs the build, `go vet`,
  `go test ./...`, and the `gofmt -l` emptiness check, exiting non-zero on
  any failure. On the current empty repo it verifies `gofmt` only and skips
  build/vet/test with a notice (there is no `go.mod` to build against);
  as soon as any `*.go` file exists it requires a `go.mod` and runs the
  full gate. It writes no binary into the repo.
