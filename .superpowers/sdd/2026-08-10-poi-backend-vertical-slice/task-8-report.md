# Task 8 RED milestone

## 2026-08-11

`cd backend && go test -count=1 ./internal/content/importing ./internal/adapters/objectstore` exited 1 as expected. The failure is exclusively the missing Task 8 production surface: `NewService`, `Record`, `GenerateMatches`, `NewMemoryStore`, and their dependent importing/objectstore domain types are undefined. Task 7 parser files compile independently; no unrelated baseline failure was observed.

The privacy-safe RED tests define duplicate SHA/parser idempotency and parser replay; legal transitions, optimistic concurrency, final-decision idempotency, retry before and after POI creation, and redacted errors; deterministic exact/name-only/multiple/fuzzy matching; the three POI-seam decisions; and bounded in-memory private object behavior with no network.

## STEP-003 green evidence — 2026-08-11

- RED: `cd backend && go test -count=1 ./internal/content/poi -run 'Test(CreateDraftFromImportReturnsOneDurablePOIForTheSameImportRecord|CurrentComparableFieldsExposeChineseTextAndOpeningPeriods)'` exited 1 before the seam extension: `ImportRecordID`, Chinese comparable text, opening periods, and category fields were absent.
- GREEN: `cd backend && go test -count=1 -race ./internal/content/importing ./internal/content/poi ./internal/adapters/objectstore` exited 0. The three packages passed in 2.656s, 2.499s, and 2.957s respectively.
- Decision: a non-zero import record UUID deterministically produces the POI primary key using UUIDv5; a retry re-reads that aggregate and returns it. A zero UUID retains legacy internal import-seam behavior, while Task 8 always provides a record UUID.
- Decision: `ComparableFields` is projected from the complete POI aggregate so the POI seam exposes Chinese name/address/summary, opening periods, phone/location/price and category-specific fields without adding STEP-004 SQL.
- Decision: uploads are streamed through a bounded temporary file while hashing; parsing and private object upload rewind the file. The in-memory and injected S3-compatible adapters have no network behavior.
