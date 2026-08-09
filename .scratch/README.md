# Local Markdown Work Tracking

Stable product and architecture sources live under `docs/`. Active implementation efforts live here.

## Layout

```text
.scratch/
└── <effort-slug>/
    ├── spec.md
    ├── map.md
    └── issues/
        ├── 01-<issue-slug>.md
        └── 02-<issue-slug>.md
```

- `spec.md` defines the effort scope and acceptance criteria.
- `map.md` lists the child tickets and dependency order.
- Each issue stores one independently reviewable implementation task.
- Issue numbering starts at `01`.
- Use `Status:`, `Type:`, and `Blocked by:` metadata as defined in `docs/agents/issue-tracker.md`.
- Put investigation and implementation notes in the relevant issue, not in the stable PRD or architecture documents.
