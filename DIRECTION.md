# DIRECTION.md

**Focus:** The goal is met and DONE exists; nothing left to build. If the project is ever reopened, prove it by re-running `./verify.sh && for c in m1 m2 m3 m4 m5 m6 m7 m8; do sh checks/$c.sh; done` and fixing the first check that fails.

**Parked:** The [ux]-recorded polish gaps (whole-screen clears on entry and push redraws, `--help` dead-end, uppercase U/D/L/R ignored in game, "1 moves" pluralization) — they are not GOAL.md success criteria and the goal is met; do not start them unless the goal reopens. A version bump past 0.2.0 and the `v*` tag push remain a person's acts (tag v0.2.0 suggested in NOTES.md).

**Watch:** The [qa] note's "flicker count = 1 clear on entry only" is contradicted by the [ux] player measurement (2 clears on entry + a clear per push redraw); the player's measurement stands. If polish ever resumes, attack the redraw path in ui.go first and re-measure with the raw-output clear count, not by eye.

**Rulings:**
- Release/tag/merge-gated checks count as passing when their only unmet part is a person's act: m8 proves 0.2.0 locally (workflow parses, tag==manifest step, linux/amd64 build); DONE was created on that basis.
- The [ux] flicker measurement outranks the [qa] "1 clear" claim; the gap is real but parked as post-goal polish, no fix item filed (goal met, no GOAL.md criterion covers it).
- Evidence captures under .git/openloop-evidence/ux/ are text renders named `.png`; qa already ruled that a cosmetic slip, not a reject — no rename increment.
- ci.yml's solver step (fetch both pinned sets, solve first puzzle each, replay to `solved`) satisfies the "Done means" CI item; the push run itself is a person's act.
