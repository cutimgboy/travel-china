import { expect, test, vi } from "vitest";

async function loadComposeRefs(): Promise<
  <T>(
    ...refs: Array<((value: T | null) => void) | { current: T | null } | null>
  ) => (value: T | null) => void
> {
  try {
    const modulePath = "./compose-refs";
    return (await import(modulePath)).composeRefs;
  } catch {
    return () => () => undefined;
  }
}

test("composeRefs delivers mount and cleanup values to object and callback refs", async () => {
  const composeRefs = await loadComposeRefs();
  const objectRef: { current: HTMLDivElement | null } = { current: null };
  const callbackRef = vi.fn<(node: HTMLDivElement | null) => void>();
  const node = document.createElement("div");
  const ref = composeRefs(objectRef, callbackRef);

  ref(node);
  expect(objectRef.current).toBe(node);
  expect(callbackRef).toHaveBeenLastCalledWith(node);

  ref(null);
  expect(objectRef.current).toBeNull();
  expect(callbackRef).toHaveBeenLastCalledWith(null);
});
