"use client";

import { useTranslations } from "next-intl";

export default function PoisError({ reset }: { reset: () => void }) {
  const t = useTranslations("Poi.list");

  return (
    <main className="mx-auto flex min-h-[50vh] max-w-7xl items-center px-4 py-12 sm:px-6 lg:px-8">
      <section
        className="border-border bg-surface w-full rounded-[var(--radius-container)] border p-6 shadow-[var(--shadow-raised)]"
        role="alert"
      >
        <h1 className="text-text text-xl font-semibold">{t("errorTitle")}</h1>
        <p className="mt-2 text-[var(--color-text-secondary)]">
          {t("errorBody")}
        </p>
        <button
          className="rounded-control bg-action-primary text-surface hover:bg-action-primary/90 mt-5 px-4 py-2 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
          onClick={reset}
          type="button"
        >
          {t("retry")}
        </button>
      </section>
    </main>
  );
}
