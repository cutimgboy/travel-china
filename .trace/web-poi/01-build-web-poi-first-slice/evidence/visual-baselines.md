# Visual baseline evidence

The approved 1440×900 baselines are versioned at:

- `apps/web/tests/poi-visual.spec.ts-snapshots/web-pois-list.png`
- `apps/web/tests/poi-visual.spec.ts-snapshots/web-pois-detail.png`

The final Playwright run matched both files exactly and also passed the 1024px navigation, category selection, link activation, hover/focus, and overflow assertions. Both baselines contain application UI only; the Next.js development toolbar is disabled for the test environment.
