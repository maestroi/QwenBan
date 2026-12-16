# CHECKS.md — one acceptance check per ACCEPTANCE.md milestone, judged from
# the product (run it, drive it with `openloop play`), never from the plan or
# the author's notes. Each exits 0 exactly when its milestone is met.

- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh` — weak until the flicker fix lands: it passes while the board clears the whole screen every frame (six `\e[2J` in a 3-move recording, flicker over SSH); the fix item makes it assert one clear, on entry only.
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`