<!-- openloop:loop-tools -->
## OpenLoop's helpers (kept by the loop; do not edit this block)

- `/home/openloop/.local/bin/openloop play [--size 100x40] -- CMD ... < SCRIPT`: drives a terminal UI like a person (wait/expect text, type, key, screen FILE, ended); exits 0 when every step passes, else prints the failing step and the screen. Use it instead of hand-written tmux send-keys/sleep/capture-pane, also inside checks.
- `/home/openloop/.local/bin/openloop look SHOT [--before EARLIER] [--ref REFERENCE] -o OUT.png`: a screenshot side by side with an earlier one or a reference, changes in red, with a printed list of shapes and how far it agrees with the reference.
- `/home/openloop/.local/bin/openloop firstdiff A B [context-lines]`: the first line where two logs or traces differ, with context.
- `/home/openloop/.local/bin/openloop gate`: runs every acceptance check (CHECKS.md and each finished item's check) and lists each that fails; slow, so run it once in the background.
<!-- /openloop:loop-tools -->

# Tools: qwenban (Go terminal Sokoban)

## Repo state (updated after M1)
- M1 merged the v0.1.0 game source from `openloop/bench-2026-12-15-1500` onto this branch:
  main.go, game.go, headless.go, levels.go, tui.go + *_test.go, levels/000.txt + LICENSE,
  go.mod/go.sum, VERSION, CHANGELOG.md, README.md, TRY-IT.md, .github/workflows/{ci,release}.yml.
  The branch keeps its own 0.2.0 docs (GOAL.md, PLAN.md, ARCHITECTURE.md, CHECKS.md, …) and its
  checks/m1.sh…m10.sh; the prior goal's checks are archived under
  `goals/01-qwenban-a-sokoban-game-written/checks/` (historical, not run).
- The committed root `qwenban` binary is untracked (`/qwenban` in .gitignore); rebuild with
  `go build -o qwenban .` and the tree stays clean. verify.sh is now the real gate.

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
