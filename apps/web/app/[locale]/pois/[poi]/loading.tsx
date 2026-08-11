import { useTranslations } from "next-intl";

export default function Loading() {
  const t = useTranslations("Poi.detail");

  return (
    <main className="bg-[var(--color-surface-subtle)] py-8 sm:py-10">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <section
          aria-busy="true"
          aria-label={t("gallery")}
          className="h-[360px] animate-pulse rounded-xl bg-[var(--color-surface-muted)]"
          role="status"
        />
      </div>
    </main>
  );
}
