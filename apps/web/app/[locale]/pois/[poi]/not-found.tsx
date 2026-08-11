import { useTranslations } from "next-intl";

export default function NotFound() {
  const t = useTranslations("Poi.detail");

  return (
    <main className="bg-[var(--color-surface-subtle)] py-12">
      <section className="bg-surface mx-auto max-w-7xl rounded-xl px-6 py-12 text-center shadow-[var(--shadow-raised)] sm:px-10">
        <h1 className="text-2xl font-semibold text-[var(--color-text-primary)]">
          {t("notFoundTitle")}
        </h1>
        <p className="mx-auto mt-3 max-w-lg text-[var(--color-text-secondary)]">
          {t("notFoundBody")}
        </p>
      </section>
    </main>
  );
}
