import { expect, test } from "vitest";

async function loadMergeClasses(): Promise<(...inputs: unknown[]) => string> {
  try {
    const modulePath = "./merge-classes";
    return (await import(modulePath)).mergeClasses;
  } catch {
    return () => "";
  }
}

test("mergeClasses resolves conflicting Tailwind utilities to the last class", async () => {
  const mergeClasses = await loadMergeClasses();

  expect(mergeClasses("px-2", false && "hidden", "px-4")).toBe("px-4");
});
