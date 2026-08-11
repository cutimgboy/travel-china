import { describe, expect, it } from "vitest";

import { isWebLocale, toPublicLocale, webLocales } from "./locales";

import en from "../../messages/en.json";
import fr from "../../messages/fr.json";
import id from "../../messages/id.json";
import italian from "../../messages/it.json";
import ja from "../../messages/ja.json";
import ko from "../../messages/ko.json";
import ms from "../../messages/ms.json";
import pt from "../../messages/pt.json";
import ru from "../../messages/ru.json";
import th from "../../messages/th.json";
import vi from "../../messages/vi.json";
import zhCN from "../../messages/zh-CN.json";
import zhTW from "../../messages/zh-TW.json";

const catalogs = {
  en,
  "zh-CN": zhCN,
  "zh-TW": zhTW,
  ja,
  ko,
  vi,
  th,
  ms,
  fr,
  it: italian,
  id,
  ru,
  pt,
} as const;

function flatten(value: unknown, prefix = ""): Record<string, string> {
  if (typeof value === "string") return { [prefix]: value };
  if (!value || typeof value !== "object") return {};

  return Object.entries(value).reduce<Record<string, string>>(
    (messages, [key, nested]) => ({
      ...messages,
      ...flatten(nested, prefix ? `${prefix}.${key}` : key),
    }),
    {},
  );
}

describe("web locales", () => {
  it("uses the exact supported locale order and maps Chinese to the public API locale", () => {
    expect(webLocales).toEqual([
      "en",
      "zh-CN",
      "zh-TW",
      "ja",
      "ko",
      "vi",
      "th",
      "ms",
      "fr",
      "it",
      "id",
      "ru",
      "pt",
    ]);
    expect(toPublicLocale("zh-CN")).toBe("zh");
    for (const locale of webLocales.filter((value) => value !== "zh-CN")) {
      expect(toPublicLocale(locale)).toBe(locale);
    }
    expect(isWebLocale("zh")).toBe(false);
  });

  it("keeps every catalog complete and localized", () => {
    const englishKeys = Object.keys(flatten(en)).sort();

    for (const [locale, catalog] of Object.entries(catalogs)) {
      const flattened = flatten(catalog);
      expect(Object.keys(flattened).sort(), locale).toEqual(englishKeys);
      for (const [key, value] of Object.entries(flattened)) {
        expect(value, `${locale}:${key}`).not.toBe(key);
      }
      expect(
        flattened["Poi.category.attraction"],
        `${locale}: category`,
      ).toBeTruthy();
      expect(flattened["Poi.list.loading"], `${locale}: state`).toBeTruthy();
    }
  });
});
