# DIRECTION

**Focus:** Nothing left to build — the goal is met and DONE exists (2026-12-17).
Keep the repo green: the DONE gate re-runs m1–m8 plus verify.sh; if any fails,
fix that one regression and nothing else. Proof: `./verify.sh` and
`sh checks/m1.sh` … `sh checks/m8.sh` all exit 0.

**Parked:** No new features — saving, solver/hints, sound, colours, level
editing are GOAL.md non-goals; do not start them. No polish work either: the
docs (README, TRY-IT, CHANGELOG) are verified against real runs.

**Watch:** No failure pattern; the single pass was clean (8 recorded + 2 lead
runs, all green). The only shallow check is the plan's [devops] doc gate
(file-exists + git ancestry); its substance is covered by m8 and the devops
session's real re-runs (NOTES.md), so no strengthening item was added.

**Rulings:**
- Release/tag: pushing `v*`, the GitHub Release and any merge are a person's
  action after the goal is met; M8 is proven locally instead (release.yml
  parses; local linux/amd64 build with `-X main.version=0.1.0` prints
  `qwenban 0.1.0`; CHANGELOG extraction non-empty). The DONE gate re-runs the
  check with the tag set.
- 2026-12-17 lead: `./verify.sh` → `verify: OK` and the never-run plan
  [devops] check → exit 0; with loop-recorded m1–m8 passes, every GOAL.md
  criterion is met, so DONE was created and PLAN.md left unchanged (no
  failing check, no blocked item, no unmet milestone).
- The shallow plan [devops] check stays as-is: GOAL.md requires only the
  README (covered by m8); TRY-IT.md is a loop artifact whose quoted outputs
  were all re-run and matched in the devops session.
- REFERENCES.md exists and is left as-is: its sokobano.de link is http and
  the loop's fetcher skips it, but the three pinned raw.githubusercontent
  links (Boxoban README, `000.txt`, LICENSE) carry the format and level
  facts the goal needs.
- Evidence under `.git/openloop-evidence/ux/` are the loop's playtester
  screenshots, not output of `checks/` scripts (which persist nothing), so
  the `<check>.png/.ref.png/.txt` naming rule does not apply; no rename item.
