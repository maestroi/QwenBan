# CHECKS — qwenban

One script per ACCEPTANCE.md milestone, m1–m8 of this goal (the previous goal's
list is retired). Each exits 0 exactly when its milestone holds, judged from
the product as a person sees it (run it, drive it with `openloop play`);
none needs a merge, a pushed tag or a published release.

- **m1** (M1 the game still works): `sh checks/m1.sh`
- **m2** (M2 solve a tiny level): `sh checks/m2.sh`
- **m3** (M3 the Boxoban sets solve): `sh checks/m3.sh`
- **m4** (M4 the hint key leads to the goal): `sh checks/m4.sh`
- **m5** (M5 play your own files): `sh checks/m5.sh`
- **m6** (M6 progress survives restart): `sh checks/m6.sh`
- **m7** (M7 bad files error cleanly): `sh checks/m7.sh`
- **m8** (M8 ships as 0.2.0 — local release proof: workflows parse, release.yml's tag-vs-VERSION check and CHANGELOG-notes extraction run locally, ci.yml's solver outcome replays in a fresh clone, the stamped build prints the manifest version, VERSION and CHANGELOG agree, no binary committed): `sh checks/m8.sh`