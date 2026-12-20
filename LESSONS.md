# LESSONS.md — qwenban playbook

## Where things live
- `main.go`: `parseArgs` (flags `--headless`, `--version`, `--level N`, `--moves M`; no `--help`), `validMoves`, `headless`, `run`; `version = "0.1.0"` overridden by `-ldflags "-X main.version=<tag>"`; `totalLevels = 100`.
- `internal/game/game.go`: `State` (`New`, `Move`, `Undo`, `Restart`, `Solved`, `Stats`, `Rows`, `direction`, `inside`) — rules only; never imports `tui` or `main`.
- `internal/levels/levels.go`: `//go:embed 000.txt`, `Parse`, `Get`, `Count`, `all`; `internal/levels/000.txt` + Apache-2.0 `LICENSE`.
- `internal/tui/tui.go`: `Run`, `app.startLevel`, `backToList`, `draw`/`drawList`/`drawPlay`, `arrowKey`, `lower` — raw mode via `golang.org/x/term`, alternate screen.
- Tests: `main_test.go`, `internal/{game,levels,tui}/*_test.go` (headless, non-TTY). Docs: `README.md`, `CHANGELOG.md`, `ARCHITECTURE.md`, `REFERENCES.md` (pinned Boxoban commit). CI: `.github/workflows/{ci,release}.yml`. Scripts: `verify.sh`, `scripts/check_levels.sh`.

## Commands that work
- `./verify.sh` — gate: `gofmt -l .` empty, build into temp, `go vet ./...`, `go test ./...`; fix formatting with `gofmt -w .`.
- `sh scripts/check_levels.sh` — all 100 levels headless vs the pinned Boxoban file (uses curl; prints `check_levels: all 100 levels match the pinned Boxoban file`).
- `go build -o qwenban .`; `./qwenban --version` → `qwenban 0.1.0` (tag build `qwenban v0.1.0`). Never `go build ./...` at root: it drops the binary in cwd.
- Level 1 solve: `./qwenban --headless --level 1 --moves uuuudddruuuurdrulullldr` → 10-row board + `solved`, exit 0 (uppercase same); `--moves ""` → board + `not solved`, exit 0; `--moves x` → `qwenban: invalid move "x": moves are l, u, r or d`, exit 1; `--level 0` / `--level 101` → one-line error exit 1.
- Interactive: `/home/openloop/.local/bin/openloop play --size 100x40 -- ./qwenban < SCRIPT` (expect list `>   1`, Enter, `Solved in 23 moves, 15 pushes. Enter: next level`; same solution as WASD `wwwwsssdwwwwdsdwawaaasd`).
- Release build: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-s -w -X main.version=v0.1.0" -o /tmp/opencode/qwenban-linux-amd64 .`.

## Conventions
- Board chars `#` wall, `@` player, `+` player on goal, `$` box, `*` box on goal, `.` goal, space floor; moves `l u r d`, uppercase = push but the game computes pushes; blocked moves change nothing and count nothing; solved = every box on a goal.
- Level N is puzzle N−1 of `unfiltered/test/000.txt` at the commit in `REFERENCES.md`; 10 rows × 10 chars; shipped levels must match row for row.
- Stack: Go 1.27, stdlib + `golang.org/x/term` only; no Makefile. Quit restores terminal (`\x1b[?25h`, `\x1b[?1049l`); resize redraws in place.
- Release: tag `v*` runs `release.yml`, extracts the `## [<tag>]` CHANGELOG section with awk, uploads `qwenban-linux-amd64`, publishes a GitHub Release. `CHANGELOG.md` must exist with a non-empty section for the tag (v0.1.0: `## [0.1.0] - 2026-12-20` + `### Added`).
- Deliverables: `README.md` (install, keys, headless, Boxoban source, licence), `CHANGELOG.md`, both workflows, `internal/levels/LICENSE`.

## Mistakes and dead ends to avoid
- Claiming "done" with files absent: QA reopened missing README/workflows/CHANGELOG and a failing awk extractor; verify the artifact and real output, not the commit message.
- Don't add `--help` or list title/key hints to chase GOAL — it does not ask for them; unknown flags (including `--help`) are one-line errors by design.
- At 80x24 the status line wraps (`q` / ` quit`) and the list shows bare numbers — known cosmetic quirks, not goal requirements.
- `openloop look` declines plain ASCII captures (`not a PPM… or a terminal capture drawn with ▀ ▄ █`); use real terminal captures or text reports.
- Never record a golden from own output; the external reference is the pinned Boxoban file via `scripts/check_levels.sh`. `verify.sh` passes with a note when no `.go` file exists.
- Never commit `qwenban` or other build output (`/qwenban` is ignored). GitHub CI/release cannot run locally: reproduce the workflow steps locally and say so.
