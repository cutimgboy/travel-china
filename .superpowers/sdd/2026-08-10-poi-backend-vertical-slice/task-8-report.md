# Task 8 RED milestone

## 2026-08-11

`cd backend && go test -count=1 ./internal/content/importing ./internal/adapters/objectstore` exited 1 as expected. The failure is exclusively the missing Task 8 production surface: `NewService`, `Record`, `GenerateMatches`, `NewMemoryStore`, and their dependent importing/objectstore domain types are undefined. Task 7 parser files compile independently; no unrelated baseline failure was observed.

The privacy-safe RED tests define duplicate SHA/parser idempotency and parser replay; legal transitions, optimistic concurrency, final-decision idempotency, retry before and after POI creation, and redacted errors; deterministic exact/name-only/multiple/fuzzy matching; the three POI-seam decisions; and bounded in-memory private object behavior with no network.
