# Task 15 Status mutation evidence

- Temporary, uncommitted change in Task 14 ticket: `Status: resolved` → `Status: resolved-but-not-terminal`.
- Immutable Task 14 AC-002 substring command: exit `0`.
- Task 15 exact Status-field command: exit `1` with `AssertionError`.
- After restoring Task 14 ticket to the single `Status: resolved` field, the Task 15 exact command: exit `0`.
- `git diff` for Task 14 ticket was empty after restoration; the malformed mutation was never committed.
