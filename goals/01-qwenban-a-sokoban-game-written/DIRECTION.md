# DIRECTION.md

**Focus:** Nothing left to build — the goal is met and DONE exists (all of verify.sh + checks/m1..m8 exit 0, run 2026-12-16). If the project is ever reopened, prove it by re-running `./verify.sh && for c in m1 m2 m3 m4 m5 m6 m7 m8; do sh checks/$c.sh; done` and fixing the first check that fails.

**Parked:** No new features. GOAL.md non-goals stay out: saving progress, other level files, solver/hints, sound, mouse, colours, level editing.

**Watch:** None. One pass, nine greens, no repeated failure area; the only past drift (docs vs code) was closed by the release-prep increment and m8.

**Rulings:**

- A pushed tag, a published GitHub Release, and the real CI run are a person's acts, so no check may require them: M8 is proven locally (workflows present, local tag v0.1.0 builds and `--version` prints 0.1.0). Keep this framing if the goal is reopened.
- The local tag v0.1.0 sits on a commit before the release-prep docs; before a person cuts the release, re-point it with `git tag -f v0.1.0 <final-commit>` (devops ruling, still holds).
- Published Boxoban solution files are unverified upstream and are not used; solutions are search-generated and committed, proven by `solved` on all 100 headless. Do not chase the upstream source.
- The `<check>.png/.ref.png/.txt` evidence-naming rule applies to checks that write evidence files; m1–m8 print text to stdout instead, and the first-play text terminal captures named `.png` were ruled acceptable ("minor slips, not rejects") — this is a text game.
- `--help` printing Go's boilerplate error and the level list lacking PgUp/PgDn were noted in the first play as minor gaps GOAL.md does not promise; no fix items were added for them.
- The binary `qwenban` must stay gitignored (`/qwenban` in .gitignore, untracked — verified); never commit build output.
