<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

## Project tools (qwenban)

Language and stack (from GOAL.md): Go, standard library only plus
`golang.org/x/term` if raw terminal mode needs it. Sokoban game, one binary
built at the repo root.

### Versions and environment

- Go 1.27 required; installed: `go1.27.0 linux/amd64` at `/usr/local/go/bin/go`
  (`gofmt` next to it). `go env`: GOROOT `/usr/local/go`, GOPATH
  `/home/openloop/go`, GOMODCACHE `/home/openloop/go/pkg/mod`, GOFLAGS empty.
- Network reaches `proxy.golang.org` (HTTP 200), so `go mod download` of
  `golang.org/x/term` works when it is added.
- Repo state: module `qwenban` (`go.mod`, go 1.27.0, requires
  `golang.org/x/term` v0.49.0 + `golang.org/x/sys` indirect, `go.sum`
  present); packages `game`, `levels`, `tui` plus root `main.go`; tests exist
  in `game` and `levels`. `checks/m*.sh` are the plan's acceptance checks,
  not part of the gate.

### Commands

- Build (the goal's own command): `go build -o qwenban .` at the repo root.
- Side-effect-free build (writes binaries only into the given dir, works for
  one or many packages): `go build -o "$(mktemp -d)/" ./...`
- Vet: `go vet ./...`
- Tests: `go test ./...` (repo has no tests yet; add `_test.go` files as the
  plan grows — GOAL.md's CI runs `go test ./...`).
- Format: `gofmt -l .` must print nothing; fix with `gofmt -w <files>`.
- Run: `./qwenban` (level list), `./qwenban --level N`, `./qwenban --version`,
  `./qwenban --headless --level N --moves luLD...` (see GOAL.md).
- Gate: `./verify.sh` — runs build + vet + test + gofmt only; it exits 0 while
  the repo has no Go module (bootstrap), and must stay green for every
  increment. Acceptance checks live in `checks/*.sh`, never in verify.sh.

### Gotchas

- `go build ./...` without `-o` writes the executable into the current
  directory when exactly one main package matches; always pass `-o "$dir/"`
  (trailing slash) so no binary lands in the repo. `.gitignore` does not yet
  list `qwenban` — keep build output out of the tree (temp dir, or add it).
- A module with `go.mod` but zero `.go` packages makes `go build/vet/test
  ./...` exit 1 ("matched no packages"); verify.sh treats "no .go files" as
  nothing-to-check, don't "fix" that by forcing a build.
- `.go` files present but no `go.mod` is a real failure — verify.sh exits 1.
- Levels: the first 100 Boxoban puzzles (pinned commit
  `78011d8c86ad423bfb2e1005012393b4c3c24409`, see REFERENCES.md) must be
  embedded in the binary; Apache-2.0 LICENSE must ship next to them. The m4
  check fetches the pinned file (fallback cache `/tmp/opencode/boxoban`).
- TUI: use the alternate screen and restore the terminal on quit (GOAL.md);
  drive it with `openloop play` when testing by hand, not tmux send-keys.
