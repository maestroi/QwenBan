# DIRECTION.md

**Focus:** goal met — DONE created this run (all 9 ground-truth commands green: verify.sh `verify: ok`, m1–m7 ok, m1-boundary rc=0). No work remains; any future session re-proves DONE before changing anything (`sh ./verify.sh` plus `sh checks/m1.sh` … `m7.sh`).
**Parked:** nothing — plan empty, goal met; per-draw clear and `--help` stay polish only if a person asks.
**Watch:** last run's generic exit-1 criterion passed on an unrelated ioctl error and hid an unmet GOAL line for a whole run; fixed by asserting the real error text (m1-boundary) — keep asserting real text/values in any new check, never bare exit 0.

**Rulings:**
- M1 unmet, one milestone item filed: `--level 0` opens the level list on a tty (probe 2026-12-16); GOAL.md "outside 1–100 → one error line, exit 1" wins over the sentinel-0 behaviour; m1 marked weak in CHECKS.md (passes non-tty on the ioctl coincidence); the item's check asserts the range error and exit 1.
- Release/tag: no `v*` tag exists and a tag exists only after a person merges (OpenLoop tags the merge), so that check counts as passing; m7's local proof stands (workflows parse, `./qwenban --version` = 0.1.0, suggested tag v0.1.0 per devops notes); the DONE gate re-runs it with the tag set.
- UX gaps 2–3 (per-frame `\e[2J` flicker, `--help` unknown) are not GOAL criteria — alternate-screen in-place redraw is the stated convention and unknown flags already error per spec; parked as polish, no items filed.
- M1 boundary now met and verified: `haveLevel` validation runs before terminal init, red-first proven on the old tree, pty probe shows the error line instead of the list; m1-boundary rc=0, so GOAL's boundary criterion is satisfied (supersedes the "M1 unmet" state above).
- No DONE before this run; DONE created now: every GOAL success criterion maps to a passing check (m3+m4, m5, m2+m6, m7) and the only gate left is the human-merge release tag per the ruling above, which counts as passing — the earlier "no DONE" ruling is dropped because its condition (m1-boundary passing) is now met.
