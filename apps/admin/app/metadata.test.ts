import { describe, expect, it } from "vitest";

import { metadata } from "./layout";
import robots from "./robots";

describe("Admin crawler policy", () => {
  it("exports noindex and nofollow from the actual root layout metadata", () => {
    expect(metadata.robots).toMatchObject({
      follow: false,
      index: false,
    });
  });

  it("disallows every crawler through the actual robots route", () => {
    expect(robots()).toEqual({
      rules: { disallow: "/", userAgent: "*" },
    });
  });
});
