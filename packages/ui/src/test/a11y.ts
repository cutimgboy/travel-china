import axe from "axe-core";
import { expect } from "vitest";

const jsdomUnsupportedRules = {
  "color-contrast": { enabled: false },
  "color-contrast-enhanced": { enabled: false },
} as const;

export async function expectNoA11yViolations(
  container: Element,
): Promise<void> {
  const results = await axe.run(container, { rules: jsdomUnsupportedRules });

  expect(results.violations).toEqual([]);
}
