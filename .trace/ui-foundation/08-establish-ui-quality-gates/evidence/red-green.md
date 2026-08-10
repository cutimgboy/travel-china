# Task 8 RED → GREEN evidence

- Visual setup reporting no tests was not counted as RED. Once real specs were present, `pnpm test:visual` failed screenshot assertions for missing `web-cities-default.png` and `admin-cities-compact.png` after route readiness assertions passed. `pnpm test:visual:update` generated the three required PNGs; the unchanged normal suite then passed.
- Temporary controlled mutations showed the former boundary checker exited 0 for each required forbidden class. The strengthened checker rejected deep UI imports, Radix/TanStack implementation imports, hardcoded UI tokens, UI-domain exports, application imports, and Vite artifacts. The durable Node suite passed 7 tests.
- The first-image LCP test was changed first and failed with expected `loading="eager"` / received `loading="lazy"`. The first city is now eager and preloaded; later cards remain lazy, and the focused suite passed 5/5.
- Raw Admin SSR HTML has no input style. The visual warning's temporary `caret-color: transparent` style came from Playwright screenshot caret hiding; setting `caret: "initial"` eliminated that screenshot-race warning without altering application markup.
