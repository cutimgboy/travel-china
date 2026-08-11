"use client";

import Image from "next/image";
import { useTranslations } from "next-intl";
import { useSearchParams } from "next/navigation";
import { useState } from "react";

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

export interface WebShellProps extends Readonly<React.PropsWithChildren> {
  locale: WebLocale;
}

export function WebShell({ children, locale }: WebShellProps) {
  const t = useTranslations("Shell");
  const pathname = usePathname();
  const searchParams = useSearchParams();
  const [isMenuOpen, setIsMenuOpen] = useState(false);
  const query = searchParams.toString();
  const currentHref = query ? `${pathname}?${query}` : pathname;

  return (
    <>
      <header className="sticky top-0 z-50 bg-[var(--color-surface-raised)] shadow-[var(--shadow-raised)]">
        <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
          <Link
            aria-label={t("brand")}
            className="flex shrink-0 items-center"
            href="/pois"
          >
            <Image
              alt=""
              height={40}
              priority
              src="/icons/logo.svg"
              width={40}
            />
          </Link>

          <nav
            aria-label={t("primaryNavigation")}
            className="hidden md:flex md:items-center md:gap-8"
          >
            <Link
              className="text-action-primary font-medium transition-opacity hover:opacity-80"
              href="/pois"
            >
              {t("pois")}
            </Link>
          </nav>

          <div className="relative flex items-center gap-2">
            <details className="group">
              <summary
                aria-label={t("language")}
                className="hover:text-action-primary cursor-pointer list-none rounded-md px-3 py-2 text-sm font-medium text-[var(--color-text-secondary)] transition-colors hover:bg-[var(--color-surface-subtle)] [&::-webkit-details-marker]:hidden"
              >
                <span>{localeNames[locale]}</span>
                <span aria-hidden="true" className="ml-1">
                  ⌄
                </span>
              </summary>
              <ul
                aria-label={t("language")}
                className="border-border shadow-overlay absolute right-0 mt-2 max-h-80 w-48 overflow-y-auto rounded-lg border bg-[var(--color-surface-raised)] py-1"
              >
                {webLocales.map((targetLocale) => (
                  <li key={targetLocale}>
                    <Link
                      aria-current={
                        targetLocale === locale ? "page" : undefined
                      }
                      className={`hover:text-action-primary block px-4 py-2 text-sm transition-colors hover:bg-[var(--color-surface-subtle)] ${targetLocale === locale ? "text-action-primary font-medium" : "text-[var(--color-text-secondary)]"}`}
                      href={currentHref}
                      locale={targetLocale}
                      onClick={() => setIsMenuOpen(false)}
                    >
                      {localeNames[targetLocale]}
                    </Link>
                  </li>
                ))}
              </ul>
            </details>
            <button
              aria-controls="web-menu"
              aria-expanded={isMenuOpen}
              aria-label={t("toggleNavigation")}
              className="hover:text-action-primary rounded-md p-2 text-[var(--color-text-secondary)] transition-colors hover:bg-[var(--color-surface-subtle)] md:hidden"
              onClick={() => setIsMenuOpen((open) => !open)}
              type="button"
            >
              <span aria-hidden="true" className="text-xl leading-none">
                {isMenuOpen ? "×" : "☰"}
              </span>
            </button>
          </div>
        </div>
        {isMenuOpen ? (
          <div
            className="border-border border-t bg-[var(--color-surface-raised)] px-4 py-3 md:hidden"
            id="web-menu"
          >
            <nav
              aria-label={t("mobileNavigation")}
              className="mx-auto flex max-w-7xl flex-col gap-1"
            >
              <Link
                className="hover:text-action-primary rounded-md px-3 py-2 font-medium text-[var(--color-text-secondary)] transition-colors hover:bg-[var(--color-surface-subtle)]"
                href="/pois"
                onClick={() => setIsMenuOpen(false)}
              >
                {t("pois")}
              </Link>
            </nav>
          </div>
        ) : null}
      </header>
      {children}
    </>
  );
}
