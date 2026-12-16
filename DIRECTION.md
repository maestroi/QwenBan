# DIRECTION.md

**Focus:** the one open GOAL line: a `--level` outside 1–100 must print one range-error line and exit 1 before the terminal is touched — today `--level 0` opens the level list on a real tty (lead pty probe 2026-12-16; non-tty fails only on the terminal ioctl, so m1.sh passes for the wrong reason). Prove: `sh -c 'out=$(./qwenban --level 0 2>&1); rc=$?; echo "$out" | grep -q "out of range" && [ "$rc" -eq 1 ]'`.

**Parked:** per-draw full clear (`\e[2J` flicker over SSH) and `--help` — GOAL's convention (alternate screen, redraw in place) is met and unknown flags already error as specified; both are polish after the boundary fix, no plan items. Hand-solving levels 2–100 — covered by TestAdvance and m4/m5, not a GOAL gap.

**Watch:** a green check hid an unmet GOAL line for a whole run: m1's generic criterion (exit 1 + one line, non-tty) is satisfied by an unrelated ioctl error. When a check's criterion is generic and the behaviour is terminal-dependent, run it on a pty or assert the real error text — judge checks, not just results.

**Rulings:**
- M1 unmet, one milestone item filed: `--level 0` opens the level list on a tty (probe 2026-12-16); GOAL.md "outside 1–100 → one error line, exit 1" wins over the sentinel-0 behaviour; m1 marked weak in CHECKS.md (passes non-tty on the ioctl coincidence); the item's check asserts the range error and exit 1.
- Release/tag: no `v*` tag exists and a tag exists only after a person merges (OpenLoop tags the merge), so that check counts as passing; m7's local proof stands (workflows parse, `./qwenban --version` = 0.1.0, suggested tag v0.1.0 per devops notes); the DONE gate re-runs it with the tag set.
- UX gaps 2–3 (per-frame `\e[2J` flicker, `--help` unknown) are not GOAL criteria — alternate-screen in-place redraw is the stated convention and unknown flags already error per spec; parked as polish, no items filed.
- No DONE this run: all 8 ground-truth commands are green (verify.sh `verify: ok`; m1–m7 ok) but the boundary criterion is unmet, so the goal is not met; DONE only once the M1-boundary check passes.
