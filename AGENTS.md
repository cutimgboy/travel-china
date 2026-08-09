# Travel China Codex Instructions

## Start here

Before changing the repository, read documents in this order:

1. `docs/README.md` for document ownership and navigation.
2. `CONTEXT.md` for canonical domain language.
3. The relevant stable product or architecture document under `docs/`.
4. The active `.scratch/<effort>/spec.md`, `map.md`, and issue files when they exist.

Do not use the previous React/Vite prototype as an implementation baseline. This repository is a greenfield rewrite; the prototype is only a visual, interaction, and static-asset reference.

## Stable sources

- Product requirements: `docs/product/product-requirements.md`
- Project startup specification: `docs/architecture/project-bootstrap.md`
- System architecture: `docs/architecture/system-architecture.md`
- Domain glossary: `CONTEXT.md`

The project bootstrap specification records the latest architecture and rewrite decisions. Detailed fields, dictionaries, page requirements, and acceptance rules remain owned by the product requirements document. Domain terminology must follow `CONTEXT.md`.

## Active work

Issues and implementation specs are local Markdown files under `.scratch/`. Follow:

- `docs/agents/issue-tracker.md`
- `docs/agents/triage-labels.md`
- `docs/agents/domain.md`

Do not place temporary implementation notes in stable product or architecture documents.

## Architecture invariants

- Frontend: independent Next.js Web and Admin applications.
- Backend: Go modular monolith API plus Go Worker.
- Data: PostgreSQL/PostGIS single write primary.
- HTTP contract: versioned OpenAPI; generated Go server types and TypeScript client.
- Browser and Next.js applications never access PostgreSQL directly.
- POI has six fixed main types; 酒店 and 交通枢纽 are independent objects.
- Public reads use published content; drafts never enter public cache, search, or Sitemap.
- V1 does not add Redis, a message broker, an independent Gateway, Kubernetes, microservices, real transactions, or real AI without an approved requirement and architecture update.

## Documentation changes

- Keep local Markdown links valid.
- Update `CONTEXT.md` only for domain vocabulary; never add implementation details to it.
- Record hard-to-reverse, surprising trade-offs in `docs/adr/` only when an ADR is justified.
- Update `docs/README.md` whenever a stable document is added, moved, or superseded.
- Preserve the greenfield rewrite decision; do not introduce gradual Vite migration or a long-lived `legacy` application.
