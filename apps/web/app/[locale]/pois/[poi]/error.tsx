"use client";

import { useTranslations } from "next-intl";

export default function Error({ retry }: Readonly<{ retry: () => void }>) {
  const t = useTranslations("Poi.list");

  return (
    <main className="bg-[var(--color-surface-subtle)] py-12">
      <section
        className="bg-surface mx-auto max-w-7xl rounded-xl px-6 py-12 text-center shadow-[var(--shadow-raised)] sm:px-10"
        role="alert"
      >
        <h1 className="text-2xl font-semibold text-[var(--color-text-primary)]">
          {t("errorTitle")}
        </h1>
        <p className="mx-auto mt-3 max-w-lg text-[var(--color-text-secondary)]">
          {t("errorBody")}
        </p>
        <button
          className="rounded-control bg-action-primary text-surface hover:bg-action-primary/90 mt-6 px-4 py-2 text-sm font-medium focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
          onClick={retry}
          type="button"
        >
          {t("retry")}
        </button>
      </section>
    </main>
  );
}
