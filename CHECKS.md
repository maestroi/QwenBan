# CHECKS — one script per ACCEPTANCE.md milestone; each exits 0 exactly when the milestone holds, judged from the product as a person sees it (run and driven with `openloop play`), needing no merge, tag or release.

- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **m7** (M7): `sh checks/m7.sh`
- **m8** (flicker): `sh checks/m8.sh`

Solver goal (ACCEPTANCE.md M1-M8 of the 0.2.0 goal):

- **s1** (M1): `sh checks/s1.sh`
- **s2** (M2): `sh checks/s2.sh`
- **s3** (M3): `sh checks/s3.sh`
- **s4** (M4): `sh checks/s4.sh`
- **s5** (M5): `sh checks/s5.sh`
- **s6** (M6): `sh checks/s6.sh`
- **s7** (M7): `sh checks/s7.sh`
- **s8** (M8): `sh checks/s8.sh`