import { render } from "@testing-library/react";
import { expect, test, vi } from "vitest";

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

test("expectNoA11yViolations does not request unsupported jsdom pseudo-element styles", async () => {
  const expectNoA11yViolations = await loadExpectNoA11yViolations();
  const getComputedStyle = vi.spyOn(window, "getComputedStyle");
  const { container } = render(<input aria-label="Destination" />);

  try {
    await expect(expectNoA11yViolations(container)).resolves.toBeUndefined();
    expect(
      getComputedStyle.mock.calls.some(([, pseudoElement]) => pseudoElement),
    ).toBe(false);
  } finally {
    getComputedStyle.mockRestore();
  }
});

test("expectNoA11yViolations still rejects an actual accessibility violation", async () => {
  const expectNoA11yViolations = await loadExpectNoA11yViolations();
  const { container } = render(<button type="button" />);

  await expect(expectNoA11yViolations(container)).rejects.toThrow();
});
