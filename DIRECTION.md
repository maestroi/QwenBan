# DIRECTION.md

**Focus:** the 0.2.0 solver goal is met and DONE is created; nothing is left to build. If the loop runs again, the only work is the DONE gate: re-run `sh verify.sh`, `go test ./...` and `sh checks/m1.sh` … `sh checks/s8.sh` (18 recorded pass today) and stop — no new increments. If a check regresses, file ONE `- [ ] fix:` item naming the failing command.
**Parked:** `--help` usage line, solved-screen key line showing list keys, list hint omitting A/D (NOTES "later:") — polish with no GOAL.md break; do not start. Reverse mode, RLE levels, level editor, online downloads and optimal solutions are non-goals.
**Watch:** none — no area failed repeatedly; goal 01's flicker fault stayed fixed (m8 green in this goal's runs, 1 entry-only clear).
**Rulings:**
- (2026-12-17) Release/tag: the `v*` tag and published GitHub Release exist only after a person merges (OpenLoop tags the merge), so the release criterion is proven locally — workflows exist and parse, tag-vs-version check passes for v0.1.0 against `const version = "0.1.0"`, linux/amd64 build succeeds (m7 + devops session). No plan item may require a tag, and none does.
- (2026-12-17) `--help` is an unknown flag under GOAL.md's rule (one-line error, exit 1), which the program does; a `--help` usage line is polish beyond the goal and is not planned.
- (2026-12-17) Release for this goal, 0.2.0: proven locally the same way — release.yml tag check passes for v0.2.0 against main.go, build + notes extraction verified (devops session); CI's push/PR run likewise (solver step run verbatim: `CI-SOLVER-STEP-OK`). Suggested tag v0.2.0; a person tags after merging.
- (2026-12-17) Hard-set checks run offline: `hard/000.txt` is pinned at `internal/levels/testdata/hard000.txt` (fetched once from the REFERENCES.md URL); the unfiltered set is the built-in levels 1–100. s4 proves both sets from the pinned data.
- (2026-12-17) m7 expects `qwenban 0.2.0`: GOAL.md ends this goal at 0.2.0, superseding the old ACCEPTANCE M1 text that quoted the 0.1.0 snapshot (M8/GOAL won; recorded in NOTES.md).
- (2026-12-17) Goal met: 18 recorded checks pass, both plan items green, no unchecked/blocked items, no unmet GOAL.md criterion → DONE created with each check's command and key real output; PLAN.md, CHECKS.md and REFERENCES.md kept as-is.
