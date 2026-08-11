"use client";

import Image from "next/image";
import { useTranslations } from "next-intl";
import { Suspense, useState } from "react";

import type { WebLocale } from "../../lib/i18n/locales";
import { Link } from "../../lib/i18n/routing";
import { LocaleSwitcher, LocaleSwitcherFallback } from "./locale-switcher";

export interface WebShellProps extends Readonly<React.PropsWithChildren> {
  locale: WebLocale;
}

export function WebShell({ children, locale }: WebShellProps) {
  const t = useTranslations("Shell");
  const [isMenuOpen, setIsMenuOpen] = useState(false);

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
            <Suspense
              fallback={
                <LocaleSwitcherFallback label={t("language")} locale={locale} />
              }
            >
              <LocaleSwitcher
                label={t("language")}
                locale={locale}
                onNavigate={() => setIsMenuOpen(false)}
              />
            </Suspense>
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
