# CHECKS — proof per milestone

No ground-truth check passes in this tree right now: the 07:54 harness reset left the branch docs-only (goal-1 GOAL.md, no code, no `checks/`, no `verify.sh` yet), so there is nothing to tag and nothing to run. The verified goal-1 checks (m1–m8, each tagged with its milestone) arrive with the restore increment (PLAN.md's top item) from refs/pull/16/head (30426a2), where the loop recorded them green; the DONE gate re-runs them on the committed tree.
