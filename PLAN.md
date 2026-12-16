# PLAN.md

Planned from the code as it is: goal 1's game is merged, and a killed solo session already
committed the solver (A* over pushes), the levelset parser, the progress store, the
`solve`/`play` CLI, the TUI hint key and checks m1–m7 — every one green when planned
(`./verify.sh` OK, `sh checks/m1.sh` … `sh checks/m7.sh` each OK) — plus ci.yml's solver
outcome, VERSION 0.2.0 and the CHANGELOG `## 0.2.0` section. These items re-judge each
milestone from the product; an item whose check already passes closes in one session.

Ruling (recorded): M8 asks for a `v*` tag and a GitHub Release. A person merges and
OpenLoop tags the merge, so nothing in this plan tags, pushes or publishes. M8 is proven
locally instead: both workflows parse, release.yml's tag-vs-VERSION check and
CHANGELOG-notes extraction run locally, a fresh clone builds and the stamped build prints
the manifest version, VERSION and the CHANGELOG agree, no binary is committed.
CHECKS.md's goal-1 m1–m5 list is retired for this goal's m1–m8 (done by the checks item).

- [x] M1 the game still works as today — the walking skeleton through every module (main.go CLI → internal/sokoban engine → internal/levels → internal/tui) and the MVP: build, `--version`, one-line errors, the 100 embedded levels vs the vendored Boxoban file, play/undo/restart in the terminal, headless `solved`/`not solved`, CI/release/README greps (check: `sh checks/m1.sh`)
- [x] M2 `qwenban solve` solves a tiny level — the first real use: the wiki example solves to `R` exit 0, an unsolvable file prints `no solution` exit 1, the known level-1 solution in lower case still plays headless `solved` (check: `sh checks/m2.sh`)
- [x] [ux] First play: a fresh tester, blind to the author's notes, builds the game, solves a level file with `qwenban solve`, plays the printed solution in the terminal like a person, and judges whether it is what a first-time player expects from this kind of game and what GOAL.md promises — the play is the check (the tester reports)
- [x] Checks: one script per ACCEPTANCE milestone, each exiting 0 exactly when its milestone holds — checks/m1.sh–m7.sh exist and are green; the item adds checks/m8.sh (M8's local release proof) and rewrites CHECKS.md to list m1–m8, retiring the stale goal-1 list (check: `sh -c 'for i in 1 2 3 4 5 6 7 8; do test -s checks/m$i.sh; done'`)
- [x] [devops] CI pipeline and release workflow, proven locally (nothing tagged, pushed or published): ci.yml on push+PR runs ./verify.sh and the headless outcomes; release.yml on a `v*` tag checks the tag against VERSION, builds the linux amd64 binary stamped with the version and publishes a GitHub Release with the CHANGELOG section as notes; versioning lives in VERSION; a fresh clone builds and the stamped build prints the manifest version (check: `sh -c 'python3 -c "import yaml; [yaml.safe_load(open(f)) for f in [\".github/workflows/ci.yml\", \".github/workflows/release.yml\"]]" && grep -q "verify.sh" .github/workflows/ci.yml && grep -q "tags" .github/workflows/release.yml && grep -q "action-gh-release" .github/workflows/release.yml && d=$(mktemp -d) && git clone -q . "$d/c" && cd "$d/c" && go build -ldflags "-X main.version=$(cat VERSION)" -o q . && ./q --version | grep -qx "$(cat VERSION)"'`)
- [x] M3 the Boxoban sets solve — the first ten puzzles of each vendored set (unfiltered and hard) each solve in seconds, not minutes, and every printed solution replays to `solved` (check: `sh checks/m3.sh`)
- [x] M4 the hint key leads to the goal — `h` marks the box to push next on the board and the status line names the push (rows/cols from 1, top left); following the hints solves level 1; after a wrong push `h` still leads; an unsolvable position says `no solution from here: u undo, r restart` (check: `sh checks/m4.sh`)
- [x] [ux] Play with hints: a fresh tester, blind to the author's notes, gets stuck in a level, presses `h` until led to the solution, makes a wrong push and checks `h` still leads there — the play is the check (the tester reports)
- [x] M5 play your own files — `qwenban play FILE` opens the level list for that file, titled by file name, numbered from 1, and plays them like the built-ins; a Boxoban `; N` file works the same (check: `sh checks/m5.sh`)
- [x] M6 progress survives restart — the list marks each solved level `✓` with its best result (`best N moves`) under `$XDG_DATA_HOME/qwenban/`, and quitting and starting again shows the same marks (check: `sh checks/m6.sh`)
- [x] [ux] Own files and progress: a fresh tester, blind to the author's notes, plays a level file of their own, solves a level, quits and starts again to see the marks survive — the play is the check (the tester reports)
- [x] fix: the level list of a small own file draws nonexistent levels — a 2-level file shows `-33`…`0` above level 1, breaking M5's "numbered from 1"; list only the file's levels 1..N (check: go build -o qwenban . && printf '#####\n#@$.#\n#####\n' >/tmp/qbux-fix.xsb && printf 'wait qwenban\nabsent "  -1"\nkey q\nended\n' | /home/openloop/.local/bin/openloop play --size 100x40 -- ./qwenban play /tmp/qbux-fix.xsb)
- [x] [ux] re-check: a fresh tester plays a 2-level own file end to end with openloop play — list shows only levels 1 and 2, both solve, restart shows the ✓ best marks — and ends rc=0
- [ ] M7 bad files error cleanly — a file with no level, a level not closed by walls, or boxes ≠ goals gives one line naming file and level, exit 1, never a panic (check: `sh checks/m7.sh`)
- [ ] M8 the goal ships as 0.2.0 — local proof only, no tag and no push (ruling above): CI solves a few puzzles of each vendored set and replays the solutions, VERSION and the CHANGELOG's top section agree on 0.2.0, no binary is committed (check: `sh checks/m8.sh`)
- [ ] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md match the code — ARCHITECTURE.md gains the levelset/solver/progress packages and the new commands, TRY-IT.md's steps come from this goal's checks and play evidence, never from memory (check: `grep -q "^## $(cat VERSION)" CHANGELOG.md`)
- [ ] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way the README says and uses it like a first-time person (plays the game, solves a file, follows hints, sees the marks), and judges whether it is what such a person expects (no check: the play is the check)
