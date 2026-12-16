# CHECKS.md — acceptance checks, one per milestone (see ACCEPTANCE.md)

- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`
- **m8** (M8): `sh checks/m8.sh`

Each check exits 0 exactly when its milestone holds, judged from the product
as a person sees it (the built binary, driven with `openloop play`). None of
them needs a merge, a pushed tag or a published release.