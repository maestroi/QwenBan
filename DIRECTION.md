# DIRECTION

**Focus:** Make M5's proof real: rewrite `checks/m5.sh` so every step executes and it asserts board chars, push counters, blocked-move-no-count and resize redraw; prove with `sh checks/m5.sh` (must fail while steps are skipped, pass only when they run).

**Parked:** New features and polish — the product is feature-complete and green; GOAL.md non-goals (solver, sound, colours, level editing) stay out.

**Watch:** m5 passed vacuously for two runs (comments broke the printf chain, 0 steps ran, exit 0) — a green check can prove nothing; when strengthening it, make the script fail if a step is not executed.

**Rulings:**
- The GOAL.md "Done means" release (`v*` tag, GitHub Release) exists only after a person merges; it counts as met via the local proof already run (release.yml parses, tag-vs-manifest check, local v0.1.0 build prints `qwenban 0.1.0`); the DONE gate re-runs it with the tag set.
- The devops release-prep check (`test -s README.md && test -s CHANGELOG.md` + TRY-IT ancestry) passes rc=0 as of 1220 lead run; its `[x]` stands.
- m5's vacuous pass is a weak-check defect, not a product defect: the product behaviours were proven by m6/m7 plays and the first-play tester; the fix item rewrites the script, it does not re-plan the game.