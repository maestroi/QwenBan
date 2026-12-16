# DIRECTION.md

**Focus:** the goal is met — DONE written, all checks m1–m8 + verify.sh green (re-run
once each this pass, 2026-12-16: every rc=0). No work remains; any future change must
keep `./verify.sh` and `sh checks/m1.sh … m8.sh` passing (m8 is the broadest single
proof: `sh checks/m8.sh`).

**Parked:** nothing to build. The only remaining gate is a person merging the PR, after
which OpenLoop tags v0.2.0 — never tag, push or merge from a session.

**Watch:** sessions hand-drove `./qwenban` (68 calls) and `openloop play` (54) while
checks m1–m8 and TOOLS.md already codify those jobs — use the checks and the loop's
`openloop play` driver, not ad-hoc runs and sleeps.

**Rulings:**
- M8 asks for a `v*` tag and a GitHub Release. A person merges and OpenLoop tags the
  merge, so nothing in this plan tags, pushes or publishes. M8 is proven locally
  instead: both workflows parse, release.yml's tag-vs-VERSION check and
  CHANGELOG-notes extraction run locally, a fresh clone builds and the stamped build
  prints the manifest version, VERSION and the CHANGELOG agree, no binary is committed.
  (From PLAN.md header; still holds.)
- The `<check>.png / <check>.ref.png / <check>.txt` evidence-naming convention does not
  apply here: checks m1–m8 print OK to stdout and produce no evidence files; TUI
  evidence is written by the loop itself under .git/openloop-evidence/. No rename item.
- No new tool item: the top hand-run commands are the product itself and `openloop
  play` (the loop's own driver); solve/replay/play/progress jobs already live in
  checks/m1–m8 and TOOLS.md — sessions should use those.
- Every check passes and every GOAL.md criterion is met → PLAN.md left unchanged and
  DONE created with the evidence (each command and its real output). No fix/,
  re-verify: or [ux] items were added; no `- [!]` items exist to reconsider.
- 2026-12-16 lead re-run: `./verify.sh` and `sh checks/m1.sh … m8.sh` each run once and
  all rc=0; no `- [!]` items in PLAN.md or PLAN-archive.md; every GOAL.md success
  criterion maps to a passing check (1→m1/verify, 2→m3, 3→m4, 4→m5+m6; Done-means→m8
  local proof + CHANGELOG grep). DONE stands unchanged — its recorded evidence matches
  this run exactly.
