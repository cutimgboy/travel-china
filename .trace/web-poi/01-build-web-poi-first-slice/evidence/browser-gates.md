# Browser gate evidence

- Focused Web POI suite: 4/4 passed for the two visual baselines, 1024px interaction coverage, and real publication Smoke.
- Final repository `pnpm test:visual`: 5/5 passed in a single worker, including the Admin baseline and all four Web POI tests.
- The Smoke started fresh Go fixture, PostGIS, and Next processes, verified canonical published reads, took the POI offline, and verified list and detail public reads no longer exposed it.
- Playwright completed with exit code 0 and cleaned up its fixture/Web processes.
