# CHECKS — qwenban

One script per ACCEPTANCE.md milestone. Each exits 0 exactly when the milestone holds, judged from the product as a person sees it (run it, drive it with `openloop play`); none needs a merge, a pushed tag or a published release.

- **m1** (M1): `sh checks/m1.sh`
- **m2** (M2): `sh checks/m2.sh`
- **m3** (M3): `sh checks/m3.sh`
- **m4** (M4): `sh checks/m4.sh`
- **m5** (M5): `sh checks/m5.sh`
- **m6** (M6): `sh checks/m6.sh`
- **s-m1** (M1): `sh checks/s-m1.sh`
- **s-m2** (M2): `sh checks/s-m2.sh`
- **s-m3** (M3): `sh checks/s-m3.sh`
- **s-m4** (M4): `sh checks/s-m4.sh`
- **s-m5** (M5): `sh checks/s-m5.sh`
- **s-m6** (M6): `sh checks/s-m6.sh`
- **later-level** (M1/M4): `go test -run LaterLevel -count=1 .` (solve and --headless --file reject a file whose later level is invalid: exact exit 1 + one-line `level 2 has 1 boxes and 2 goals`, empty stdout)