import { describe, expect, it, vi } from "vitest";

vi.mock("react", async (importOriginal) => {
  const actual = await importOriginal<typeof import("react")>();
  return {
    ...actual,
    cache: <Arguments extends readonly unknown[], Result>(
      read: (...arguments_: Arguments) => Result,
    ) => {
      const results = new Map<string, Result>();
      return (...arguments_: Arguments): Result => {
        const key = JSON.stringify(arguments_);
        if (!results.has(key)) results.set(key, read(...arguments_));
        return results.get(key)!;
      };
    },
  };
});

import type { PoiReader } from "./model";
import { createCachedPoiDetailReader } from "./server";

describe("cached POI detail reader", () => {
  it("deduplicates the underlying reader for the same route and locale", async () => {
    const reader: PoiReader = {
      list: vi.fn(),
      detail: vi.fn().mockResolvedValue({ kind: "not-found" }),
    };
    const read = createCachedPoiDetailReader(reader.detail.bind(reader));

    await Promise.all([
      read("missing-6d1f1f1e-1234-4abc-8def-1234567890ab", "en"),
      read("missing-6d1f1f1e-1234-4abc-8def-1234567890ab", "en"),
    ]);

    expect(reader.detail).toHaveBeenCalledTimes(1);
  });
});
