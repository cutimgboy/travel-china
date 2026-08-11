# Refine form-control focus outline

Status: resolved

Type: bugfix

Blocked by: 20

## Goal

Reduce Input and Select's adjacent semantic focus ring from 2px to 1px while
retaining the existing 1px semantic focus border, producing one continuous 2px
blue or danger outline with no offset layer.

## Scope

- Extend real rendered Input and Select focus-style regressions for normal and
  invalid states to require `focus-visible:ring-1` and reject wider nonzero
  rings and nonzero offsets.
- Change only the two base style strings from `focus-visible:ring-2` to
  `focus-visible:ring-1`.
- Inspect the requested Storybook computed styles, run the mapped gates, and
  create and close this independent Task 21 trace.

Do not modify public APIs, tokens, opacity, variants, unrelated controls, or
the closed traces for Tasks 05, 18, 19, and 20.

## Acceptance

- Normal and invalid rendered Input, plus normal and Field-invalid rendered
  Select, preserve their approved semantic border/ring color branches, use a
  1px focus ring, and contain no nonzero ring-offset utility.
- Local Storybook computed styles show a normal focused Input with a 1px
  `rgb(29, 78, 216)` border and blue `0 0 0 1px` ring, and an invalid focused
  Input with a 1px red border and red `0 0 0 1px` ring, both without a white
  offset layer.
- Focused/full UI tests, typecheck, lint, Storybook build, boundaries,
  whitespace, and Git-aware trace validation have actual passing records.

## Comments

- 2026-08-10: User explicitly approved the Task 5 follow-up Option A after
  Task 20 closed; earlier traces are immutable history only.

## Answer

Input and Select now render their existing 1px semantic focus border directly
adjacent to a 1px same-color focus ring, producing a continuous 2px normal
blue or invalid danger outline with no ring offset. Real rendered-component
regressions, local Storybook computed styles, and all mapped quality gates
passed.
