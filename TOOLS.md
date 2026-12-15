<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

# Tools: qwenban (Go terminal Sokoban)

## Repo state (read before the first increment)
- This branch (`openloop/2026-12-15-*`) was bootstrapped from docs-only `main`: GOAL.md (the new
  solver/hints/level-files/progress goal), `goals/01-*/` (archive of the finished game goal),
  REFERENCES.md, .gitignore, and a committed `qwenban` binary (added by the goal bootstrap commit
  0c82495 — GOAL.md says never commit binaries; it is tracked, so overwriting it dirties the tree).
- The finished game source (v0.1.0, Go) lives on branch `openloop/bench-2026-12-15-1500`
  (open PR https://github.com/maestroi/QwenBan/pull/1, NOT merged): main.go, game.go, headless.go,
  levels.go, tui.go + *_test.go, levels/000.txt + LICENSE, checks/m1.sh…m9.sh,
  .github/workflows/{ci,release}.yml, VERSION, CHANGELOG.md, README.md, ARCHITECTURE.md, TRY-IT.md.
- GOAL.md assumes the game already exists ("everything the game does today keeps working"), so the
  first increments must bring that code onto this branch (merge/cherry-pick from the bench branch);
  nothing else in the repo builds today. verify.sh passes in the source-free state and gates for
  real once Go files land.

## Language / stack
- Go, toolchain go1.27.0 linux/amd64 (`/usr/local/go/bin`); go.mod says `go 1.27` — older toolchains
  refuse the module. Module `qwenban`, stdlib only plus `golang.org/x/term` v0.49.0 (indirect
  `golang.org/x/sys` v0.51.0). GOPROXY `https://proxy.golang.org,direct`; the module cache
  (/home/openloop/go/pkg/mod) already holds both, so builds work offline.

## Commands (once the Go sources are on this branch)
- Build: `go build -o qwenban .` at the repo root (GOAL.md constraint) — but never commit the
  output; verify.sh builds into a temp dir instead.
- Run: `./qwenban` (TUI: level list, arrows/WASD, u undo, r restart, Esc, q);
  `./qwenban --headless --level N --moves lurd...` (scripted: prints board, last line
  `solved`/`not solved`); `./qwenban --version`; `--level N` starts a level directly.
- Tests: `go test ./...` (the bench branch carries unit + TUI tests; they run headless in CI).
- Lint: `go vet ./...` and `gofmt -l .` (must print nothing) — exactly what CI runs.
- Acceptance (the plan's, NOT verify.sh): `sh checks/m1.sh` … `checks/m9.sh`, or `openloop gate`.

## Gotchas
- verify.sh is the increment gate: gofmt + vet + build-to-temp + `go test ./...`; it exits 0 with a
  note while the repo has no `*.go` files, and fails if sources exist without go.mod. Never put
  GOAL.md acceptance checks in it.
- The TUI needs a real terminal: drive it with `openloop play` or `script -q -c`, use `--headless`
  for scripted checks.
- levels/000.txt is `go:embed`-ed with its Apache-2.0 LICENSE beside it; keep the embed paths.
- Rows/columns in messages count from 1, top left; moves are `l u r d`, upper case = push.
