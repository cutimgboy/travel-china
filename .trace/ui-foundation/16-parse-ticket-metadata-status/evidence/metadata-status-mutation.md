# Task 16 metadata Status mutation evidence

- Temporary, uncommitted Task 15 mutation: the intended top `Status: resolved` line was indented and a later standalone body line `Status: resolved` was added.
- Closed Task 15 whole-document assertion: exit `0`.
- Task 16 top-metadata parser: exit `1` with `AssertionError` for the mutation.
- After restoration, the same parser: exit `0` for Tasks 13–15.
- The Task 15 ticket diff was empty after restoration; neither temporary change was committed.
