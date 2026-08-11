# Task 4 durable source archive

> Reconstructed durable source archive from closed trace; not new execution evidence.

## Original intent and findings

Task 4 introduced generic Input and Field primitives with native passthrough, stable label/description/error association, invalid/required semantics and Stories. A later correction found that a Field-provided invalid state did not select Input's danger styling and decoration gutters did not follow the chosen size token.

## Authoritative pointers

- Original Task 4 contract/result: `.trace/ui-foundation/04-build-form-primitives/{task,result}.json`.
- Original implementation: `9af9b35b9ba746f13d67a3d694258ef697dabc2d` (`feat(ui): add form primitives`).
- Corrective Task 17 result: `.trace/ui-foundation/17-fix-form-primitive-visual-states/result.json`.
- Corrective implementation: `03c857d30a24284b9fca7160b6aa0a49ba1daf56` (`fix(ui): align form primitive visual states`).

The closed results contain the authoritative execution evidence.
