# SDD helper contract v1

This directory vendors the small, observable SDD workspace and review-package
contract used by the UI trace archive quality gate. It is versioned in the
repository so the test does not depend on a user-local plugin cache.

Contract v1:

- `sdd-workspace PLAN_FILE` creates `.superpowers/sdd/<plan-basename>/`, writes
  `.superpowers/sdd/.gitignore` as exactly `*` plus a newline, and prints the
  workspace path.
- `review-package PLAN_FILE BASE HEAD [OUTFILE]` invokes that workspace helper
  when no output file is supplied and writes a review package below it.

The scripts intentionally keep temporary workspace artifacts ignored. Durable
trace source archives are protected by Git tracking and the trace policy test.
