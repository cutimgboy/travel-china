# Issue tracker: Local Markdown

Issues and specs for this repository live as Markdown files under `.scratch/`.

## Conventions

- One feature per directory: `.scratch/<feature-slug>/`
- The specification is `.scratch/<feature-slug>/spec.md`
- Implementation tickets are stored individually at `.scratch/<feature-slug>/issues/<NN>-<slug>.md`
- Ticket numbering starts from `01`
- Triage state is recorded using a `Status:` line near the top
- Comments are appended under a `## Comments` heading

## Publishing an issue

Create the relevant file under `.scratch/<feature-slug>/`, creating the directory when necessary.

## Fetching an issue

Read the referenced ticket file. The user will normally provide its path or ticket number.

## Wayfinding

- Map: `.scratch/<effort>/map.md`
- Child ticket: `.scratch/<effort>/issues/<NN>-<slug>.md`
- Ticket type is stored in a `Type:` line
- Ticket state is stored in a `Status:` line
- Dependencies use `Blocked by: NN, NN`
- Claiming a ticket sets `Status: claimed`
- Resolving a ticket sets `Status: resolved` and records the answer under `## Answer`
