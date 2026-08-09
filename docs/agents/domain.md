# Domain Docs

This repository uses a single-context domain documentation layout.

## Before exploring

Read these files when they exist:

- `CONTEXT.md` at the repository root
- Relevant ADRs under `docs/adr/`

If they do not exist, continue silently. Domain-modeling skills will create them later when terminology or architectural decisions need to be recorded.

## Layout

```
/
├── CONTEXT.md
├── docs/adr/
└── src/
```

## Vocabulary

Use domain terms as defined in `CONTEXT.md`. Avoid introducing synonyms that conflict with its glossary.

## ADR conflicts

If proposed work conflicts with an existing ADR, report the conflict explicitly instead of silently overriding the decision.
