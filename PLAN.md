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

- [x] [ux] re-check: a fresh tester plays a 2-level own file end to end with openloop play — list shows only levels 1 and 2, both solve, restart shows the ✓ best marks — and ends rc=0
- [x] M7 bad files error cleanly — a file with no level, a level not closed by walls, or boxes ≠ goals gives one line naming file and level, exit 1, never a panic (check: `sh checks/m7.sh`)
- [x] M8 the goal ships as 0.2.0 — local proof only, no tag and no push (ruling above): CI solves a few puzzles of each vendored set and replays the solutions, VERSION and the CHANGELOG's top section agree on 0.2.0, no binary is committed (check: `sh checks/m8.sh`)
- [x] [devops] Release prep: README covers every user-facing feature of GOAL.md, CHANGELOG.md has this goal's section for a version newer than the last release, ARCHITECTURE.md and TRY-IT.md match the code — ARCHITECTURE.md gains the levelset/solver/progress packages and the new commands, TRY-IT.md's steps come from this goal's checks and play evidence, never from memory (check: `grep -q "^## $(cat VERSION)" CHANGELOG.md`)
- [x] M9 [ux] Release play: a fresh tester, blind to the author's notes, installs the product the way the README says and uses it like a first-time person (plays the game, solves a file, follows hints, sees the marks), and judges whether it is what such a person expects (no check: the play is the check)
