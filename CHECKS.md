# CHECKS

Each milestone's proof: a small script that exits 0 exactly when the
milestone holds, judged from the product (run it, drive it with
`openloop play`). None needs a merge, a pushed tag or a published release.

- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh` — rewritten: heredoc step list (16 steps, count-guarded so truncation fails), asserts standard board chars, `moves 1 pushes 1` after the push, no counter change on the blocked move, and a resize redraw (key line wraps at 30 cols, unredrawn would be clipped)
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`
- **m8** (M8): `sh checks/m8.sh`

Goal 2 (solver, hints, own level files, progress) — prefix `g2`:

- **g2m1** (M1): `sh checks/g2m1.sh`
- **g2m2** (M2): `sh checks/g2m2.sh`
- **g2m3** (M3): `sh checks/g2m3.sh`
- **g2m4** (M4): `sh checks/g2m4.sh`
- **g2m5** (M5): `sh checks/g2m5.sh`
- **g2m6** (M6): `sh checks/g2m6.sh`
- **g2m7** (M7): `sh checks/g2m7.sh`
- **g2m8** (M8): `sh checks/g2m8.sh`