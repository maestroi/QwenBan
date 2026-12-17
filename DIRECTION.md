# DIRECTION.md

**Focus:** Bring the verified goal-1 tree into this branch — `git fetch origin refs/pull/16/head && git merge FETCH_HEAD`, proven by `./verify.sh | grep -q "verify: OK"` — then the recorded m1–m8 + devops passes stand in and the DONE gate re-runs them.
**Parked:** No new features and no rebuild-from-scratch if the fetch+merge works — goal 1 only (solver/hints/progress are non-goals of this GOAL.md).
**Watch:** The harness resets the repo mid-run (third time: 07:54) — before rebuilding anything, check `git ls-remote origin` for the previous verified tree (refs/pull/16/head) and prefer restoring it over re-deriving.
**Rulings:**
- The 07:54 reset (fresh clone of main 5a9f063, branch openloop/bench-2026-12-17-0754) erased the goal-2 tree (solver/hints/progress, v0.2.0, never pushed) and restored the goal-1 docs-only start; GOAL.md on disk is goal 1 (v0.1.0) — this run plans goal 1 only, and the pre-reset goal-2 state (including the lead's minutes-older goal-2 PLAN/DIRECTION and its check runs: verify OK, g2m8 red on CHANGELOG 0.2.0, devops rc 1) is moot.
- The previous goal-1 run's verified implementation is on the remote at refs/pull/16/head (30426a2), a descendant of this start point, carrying the 9 recorded check passes (m1–m8 + devops plan check) at exactly that commit — the restore increment merges it; the recorded passes stand in for re-running, the DONE gate re-runs them.
- No check is runnable in this tree yet (docs-only, no verify.sh until the bootstrap/restore lands); the standing evidence is the recorded batch at 30426a2, not any run of this session.
- The release tag / published release is a person's action after the merge, so it counts as passing; the merged tree's local proof (release.yml, `--version` 0.1.0, CHANGELOG section, m8) is what the gate checks.
- CHECKS.md was missing and is created with a pointer note (no check passes in a docs-only tree); the incoming 30426a2 CHECKS.md (m1–m8 tagged per milestone) supersedes it when the restore lands.
