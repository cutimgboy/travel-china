# SDD ledger — plan: docs/superpowers/plans/2026-08-10-poi-backend-vertical-slice.md

Baseline: branch `codex/poi-backend-vertical-slice`, implementation merge base `a03efc1`.

Baseline note: inherited UI foundation has unrelated Prettier failures in six `packages/ui` files and Next generated-type failures before `next build`; frontend lint and 35 UI tests pass. Backend work must not modify those UI files.

Task 1: minor (deferred): `ErrorWriter` does not record failures after a response has started.
Task 1: minor (deferred): the suite does not explicitly instrument the complete middleware order; route-pattern coverage may be addressed incidentally by the required telemetry fix.
Task 1: fix round 1/5 (4 addressed, 0 open — listener cleanup, shutdown deadline, internal 404/405, Chi route telemetry; commits 9a88f68..3565a78)
Task 1: complete (commits a03efc1..3565a78, scoped review clean; deferred minors listed above)
Task 2: minor (deferred): opening-time regex admits invalid hours such as `29:59`.
Task 2: fix round 1/5 (5 addressed, 2 open — validator 405 mapping and `PoiDictionaryPage` closed-`allOf`; commits be591b4..1e432f3)
Task 2: fix round 2/5 (3 addressed, 0 open — validator 405, dictionary page schema, report evidence; commits 1e432f3..7e7bd4b)
Task 2: complete (commits 3565a78..7e7bd4b, scoped review clean; deferred Minor listed above)
Task 3: fix round 1/5 (6 addressed, 0 open — typed POI fields, NULL-aware opening uniqueness, append-only publication versions, inactive production dictionaries, sqlc model boundaries, immutable trace correction; commits 879495c..c3c4367)
Task 3: complete (commits 7e7bd4b..c3c4367, scoped review clean)
Task 4: complete (Task 14 schema repair + POI domain/persistence + Task 17/18 cross-layer repair traces closed through dac812b)
Task 5: implementation complete, pending independent rereview (commits 9dab8fb..1c30b43; implementation head cbdc2ae; Task-ID poi-backend/05-expose-admin-poi-http)
Task 5: fix round 1/5 (11 consolidated Important findings addressed, 0 known Important open — Admin route scope, deployable embedded contract, category discriminator, localized type fields, typed cursor errors, dictionary total order, money bounds, chunked-body guard, internal error logging, Admin read audit, sort-order semantics; fix commits 21bd450..1c30b43)
Task 5: minor (deferred): bounded Admin list aggregate loading remains N+1; correctness, repeatable-read snapshot, and pagination ordering are covered, with query collapse reserved for a measured performance follow-up.
Task 5: fix round 2/5 (4 consolidated Important findings addressed, 0 known Important open — isolated/correct Chi route-pattern telemetry, category-aware localized field applicability, cross-layer nonnegative sort_order invariant, declared Admin 500 responses; HTTP/PostgreSQL localized/sort/cursor evidence corrected; fix commits 1c30b43..b8f2bd9)
Task 5: fix round 3/5 (2 Important findings addressed, 0 known Important open — domain-owned historical translation normalization for unrelated mutations; race-free exact route telemetry through the full timeout chain; fix commits b8f2bd9..35b8cd1)
Task 5: complete (commits dac812b..35b8cd1 plus controller closure; independent spec/quality rereview clean; bounded Admin list N+1 retained as the documented deferred Minor)
Task 7: complete (commits 8298d03..a845b17 plus controller trace closure; independent review approved original scope and all three bounded repairs: OOXML metadata pre-open validation, package-absolute /xl targets, and exact UI加密/未提供 media placeholder; private sample retained as redacted aggregate-only verification)
Task 8: implementation review at 60071b5 found 1 Critical and 5 Important issues (pre-handler unbounded multipart validation; resolution race/orphan; invalid-record application; deleted link target; missing accepted-candidate provenance; POI error mapping). Fix round 1/5 dispatched to the original implementer; controller also required request-ID/client-IP audit metadata correction.
Task 8: fix round 1/5 implementation complete pending scoped rereview (7 addressed claims, 0 known open — request cap, locked resolution callback, invalid/deleted guards, candidate governance, POI error mapping, audit request metadata; commit 60071b5..a15cc1a).
Task 8: fix round 1/5 rereview (7 addressed, 1 new Important open — nested pool acquisition can deadlock at MaxConns saturation; fix commit 60071b5..a15cc1a). Fix round 2/5 dispatched for durable short-transaction claim/finalize with a MaxConns=1 production-seam regression.
Task 8: fix round 2/5 (1 Important addressed, 0 open — durable short-transaction claim/finalize releases the import pool connection before invoking the POI seam; MaxConns=1 production-service regression and retry/rollback/first-writer coverage; commit a15cc1a..4d090a6).
Task 8: complete (commits b687c9f..4d090a6 plus controller trace closure; independent spec/quality rereview approved with no Critical/Important findings; full scoped race, generated, sqlc, module, trace and diff checks clean).
Task 9: dependency-ready after Tasks 05, 06 and 08 closure; not started.
