import { render } from "@testing-library/react";
import { expect, test } from "vitest";

async function loadExpectNoA11yViolations(): Promise<
  (container: Element) => Promise<void>
> {
  try {
    const modulePath = "./a11y";
    return (await import(modulePath)).expectNoA11yViolations;
  } catch {
    return async () => {
      throw new Error("a11y helper is not available");
    };
  }
}

test("expectNoA11yViolations accepts accessible rendered markup", async () => {
  const expectNoA11yViolations = await loadExpectNoA11yViolations();
  const { container } = render(<button type="button">Continue</button>);

  await expect(expectNoA11yViolations(container)).resolves.toBeUndefined();
});
