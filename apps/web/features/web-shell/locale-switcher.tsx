"use client";

import { useSearchParams } from "next/navigation";

import type { WebLocale } from "../../lib/i18n/locales";
import { webLocales } from "../../lib/i18n/locales";
import { Link, usePathname } from "../../lib/i18n/routing";

const localeNames: Record<WebLocale, string> = {
  en: "English",
  "zh-CN": "简体中文",
  "zh-TW": "繁體中文",
  ja: "日本語",
  ko: "한국어",
  vi: "Tiếng Việt",
  th: "ไทย",
  ms: "Bahasa Melayu",
  fr: "Français",
  it: "Italiano",
  id: "Bahasa Indonesia",
  ru: "Русский",
  pt: "Português",
};

interface LocaleSwitcherProps {
  label: string;
  locale: WebLocale;
  onNavigate: () => void;
}

export function LocaleSwitcher({
  label,
  locale,
  onNavigate,
}: LocaleSwitcherProps) {
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const query = searchParams.toString();
  const currentHref = query ? `${pathname}?${query}` : pathname;

  return (
    <details className="group">
      <summary
        aria-label={label}
        className="hover:text-action-primary cursor-pointer list-none rounded-md px-3 py-2 text-sm font-medium text-[var(--color-text-secondary)] transition-colors hover:bg-[var(--color-surface-subtle)] [&::-webkit-details-marker]:hidden"
      >
        <span>{localeNames[locale]}</span>
        <span aria-hidden="true" className="ml-1">
          ⌄
        </span>
      </summary>
      <ul
        aria-label={label}
        className="border-border shadow-overlay absolute right-0 mt-2 max-h-80 w-48 overflow-y-auto rounded-lg border bg-[var(--color-surface-raised)] py-1"
      >
        {webLocales.map((targetLocale) => (
          <li key={targetLocale}>
            <Link
              aria-current={targetLocale === locale ? "page" : undefined}
              className={`hover:text-action-primary block px-4 py-2 text-sm transition-colors hover:bg-[var(--color-surface-subtle)] ${targetLocale === locale ? "text-action-primary font-medium" : "text-[var(--color-text-secondary)]"}`}
              href={currentHref}
              locale={targetLocale}
              onClick={onNavigate}
            >
              {localeNames[targetLocale]}
            </Link>
          </li>
        ))}
      </ul>
    </details>
  );
}

export function LocaleSwitcherFallback({
  label,
  locale,
}: Pick<LocaleSwitcherProps, "label" | "locale">) {
  return (
    <button
      aria-label={label}
      className="rounded-md px-3 py-2 text-sm font-medium text-[var(--color-text-secondary)]"
      disabled
      type="button"
    >
      {localeNames[locale]}
    </button>
  );
}
