"use client";

import Image from "next/image";
import { useTranslations } from "next-intl";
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
  const [isMenuOpen, setIsMenuOpen] = useState(false);

  return (
    <>
      <header className="sticky top-0 z-50 bg-white shadow-md">
        <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6 lg:px-8">
          <Link
            aria-label={t("brand")}
            className="flex shrink-0 items-center"
            href="/pois"
          >
            <Image alt="" height={40} priority src="/icons/logo.svg" width={40} />
          </Link>

          <nav aria-label="Primary navigation" className="hidden md:flex md:items-center md:gap-8">
            <Link
              className="font-medium text-[#C41E3A] transition-colors hover:text-[#9d1830]"
              href="/pois"
            >
              {t("pois")}
            </Link>
          </nav>

          <div className="relative flex items-center gap-2">
            <details className="group">
              <summary aria-label={t("language")} className="cursor-pointer list-none rounded-md px-3 py-2 text-sm font-medium text-slate-700 transition-colors hover:bg-slate-50 hover:text-[#C41E3A] [&::-webkit-details-marker]:hidden">
                <span>{localeNames[locale]}</span>
                <span aria-hidden="true" className="ml-1">⌄</span>
              </summary>
              <ul aria-label={t("language")} className="absolute right-0 mt-2 max-h-80 w-48 overflow-y-auto rounded-lg border border-slate-100 bg-white py-1 shadow-lg">
                {webLocales.map((targetLocale) => (
                  <li key={targetLocale}>
                    <Link
                      aria-current={targetLocale === locale ? "page" : undefined}
                      className={`block px-4 py-2 text-sm transition-colors hover:bg-slate-50 hover:text-[#C41E3A] ${targetLocale === locale ? "font-medium text-[#C41E3A]" : "text-slate-700"}`}
                      href={pathname}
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
              aria-label="Toggle navigation"
              className="rounded-md p-2 text-slate-700 transition-colors hover:bg-slate-50 hover:text-[#C41E3A] md:hidden"
              onClick={() => setIsMenuOpen((open) => !open)}
              type="button"
            >
              <span aria-hidden="true" className="text-xl leading-none">{isMenuOpen ? "×" : "☰"}</span>
            </button>
          </div>
        </div>
        {isMenuOpen ? (
          <div className="border-t border-slate-100 bg-white px-4 py-3 md:hidden" id="web-menu">
            <nav aria-label="Mobile navigation" className="mx-auto flex max-w-7xl flex-col gap-1">
              <Link
                className="rounded-md px-3 py-2 font-medium text-slate-700 transition-colors hover:bg-slate-50 hover:text-[#C41E3A]"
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
