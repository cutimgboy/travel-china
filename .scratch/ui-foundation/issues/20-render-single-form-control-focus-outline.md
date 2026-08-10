# Render a single form-control focus outline

Status: claimed

Type: bugfix

Blocked by: 18, 19

## Goal

Remove the white focus-ring offset layer from Input and Select so each focused control renders its existing semantic 1px border and 2px ring as one continuous colored outline.

## Scope

- Extend real rendered Input and Select focus-style regressions for normal and invalid states.
- Remove only `focus-visible:ring-offset-2` from the Input and Select base focus class strings.
- Inspect the local Storybook computed styles for normal blue and invalid danger focus states and run the mapped gates.
- Create and close independent Task 20 trace and report.

Do not modify Button, Dialog behavior, public APIs, semantic tokens, colors, ring/border widths, dependencies, or Tasks 05, 18, and 19 traces. Task 05 remains blocked on its separate manual Dialog keyboard acceptance.

## Acceptance

- Normal and invalid rendered Input and Select triggers retain their approved semantic border/ring branches and contain no nonzero focus ring-offset utility.
- Local Storybook computed styles show no white offset layer: normal focus is blue throughout and invalid focus is danger throughout.
- Focused/full UI tests, typecheck, lint, Storybook build, boundaries, whitespace and Git-aware trace validation have actual passing records.

## Comments

- 2026-08-10: User explicitly approved this minimal feedback correction after Tasks 18 and 19 closed; those closed traces are prior history only.
