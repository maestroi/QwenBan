# DIRECTION.md

**Focus:** the one product gap left against GOAL.md — the board clears the whole screen every frame (flicker over SSH; GOAL says "redrawn in place … not scrolled"). Redraw in place, add W/S+Esc to the list footer, and make m2 prove it: `sh checks/m2.sh` (after the strengthening to assert one `\e[2J` on entry).

**Parked:** pushing the v0.1.0 tag / publishing the release — a person merges the PR and OpenLoop tags; m7.sh stays honestly red on that alone until then, and no item may push a tag. No new features (solver, sound, level editing are non-goals).

**Watch:** the flicker gap was recorded by [ux] and again by [qa] and parked as "later: m2" twice while other items went green — a known GOAL deviation kept deferring; the plan now attacks it directly instead of parking. m7's failure is by design (human tag), not a regression.

**Rulings:**
- Pushing a tag and publishing a GitHub Release are a person's/OpenLoop's job, never a loop item; M7 stays one milestone item with check `sh checks/m7.sh`, red honestly until the tag exists.
- m2 is weak: it passes while the per-frame clear (flicker) exists, so the flicker fix and the m2.sh strengthening are ONE item, check `sh checks/m2.sh`, which must fail while the flicker exists.
- The list footer's missing W/S and Esc hints fold into that same fix item (same M2 presentation milestone, both deferred by the ux note) — not a separate item.
- Evidence files already follow `<check>.txt` (`.git/openloop-evidence/m1-m6.txt`); no rename increment needed.
