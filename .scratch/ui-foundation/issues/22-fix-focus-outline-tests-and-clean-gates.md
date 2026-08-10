# Fix focus-outline tests and clean quality gates

Status: resolved

Type: bugfix

Blocked by: 21

## Goal

Correct Task 21's focus-ring regression coverage so only `focus-visible:ring-1`
is accepted as a width utility, and make the affected UI and Storybook gates
produce clean output without masking meaningful checks.

## Scope

- Strengthen the real rendered Input and Select focus tests so a temporary
  `focus-visible:ring-1.5` mutation produces an expected RED failure in normal
  and invalid Input plus normal and Field-invalid Select coverage.
- Remove jsdom pseudo-element notices through the narrow, technically justified
  axe configuration required by its unsupported layout feature while retaining
  other accessibility violations.
- Remove the Storybook production-build chunk warning through a minimal
  bundling configuration that preserves the Storybook output.
- Append the fix-round evidence to the existing Task 5 report and create/close
  an independent Task 22 trace.

Do not change the rendered 1px focus-outline behavior, public APIs, tokens,
semantic colors, or closed Task 05/18/19/20/21 traces.

## Acceptance

- The focused real-component tests allow only `focus-visible:ring-1` as their
  ring-width utility, permit the two approved semantic color ring utilities,
  and fail against a `ring-1.5` mutation in all four required states.
- Focused and full UI tests have no jsdom pseudo-element notices while the axe
  helper still rejects an actual accessibility violation.
- Storybook builds without a Vite chunk-size warning while producing the
  expected static output.
- Focused/full affected gates, typecheck, lint, boundaries, whitespace, and
  Git-aware Task 22 trace validation have actual clean passing records.

## Comments

- 2026-08-10: Corrective task created from reviewer findings against closed
  Task 21; Task 21 remains immutable history.

## Answer

Real rendered focus tests now permit only `focus-visible:ring-1` as their
width utility and reject a verified `ring-1.5` mutation in normal/invalid
Input and normal/Field-invalid Select. The axe helper excludes only jsdom's
unsupported contrast pseudo-element analysis while still rejecting actual
accessibility violations. Storybook now performs vendor chunking, retains an
850KiB warning budget, and its final verification suppresses only Node v26's
DEP0205 runtime notice; all mapped gates then produced clean passing output.
