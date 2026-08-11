export const webLocales = [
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
] as const;

export type WebLocale = (typeof webLocales)[number];
export type PublicLocale = "zh" | Exclude<WebLocale, "zh-CN">;

export function isWebLocale(value: string): value is WebLocale {
  return (webLocales as readonly string[]).includes(value);
}

export function toPublicLocale(locale: WebLocale): PublicLocale {
  switch (locale) {
    case "zh-CN":
      return "zh";
    case "en":
    case "zh-TW":
    case "ja":
    case "ko":
    case "vi":
    case "th":
    case "ms":
    case "fr":
    case "it":
    case "id":
    case "ru":
    case "pt":
      return locale;
  }
}
