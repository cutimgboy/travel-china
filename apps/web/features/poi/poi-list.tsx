import { Badge } from "@travel-china/ui";
import { useTranslations } from "next-intl";

import type { WebLocale } from "../../lib/i18n/locales";
import { Link } from "../../lib/i18n/routing";
import { nextPageHref, serializePoiListQuery } from "./query";
import { canonicalPoiHref } from "./slug";
import type { PoiCategory, PoiListOutcome, PoiListQuery } from "./model";

const categories: readonly PoiCategory[] = [
  "attraction",
  "restaurant",
  "museum",
  "shopping",
  "experience",
  "embassy",
];

const validQueryFields = new Set([
  "limit",
  "cursor",
  "city",
  "category",
  "cuisine",
  "facility",
  "geo",
  "latitude",
  "longitude",
  "radiusMeters",
  "query",
]);

export interface PoiListProps {
  locale: WebLocale;
  outcome: PoiListOutcome;
  query: PoiListQuery;
}

export function PoiList({ locale, outcome, query }: PoiListProps) {
  const t = useTranslations("Poi");
  const list = t.raw("list") as Record<string, string>;

  if (outcome.kind === "invalid-query") {
    return (
      <ListState>
        <h1 className="text-text text-xl font-semibold">{list.errorTitle}</h1>
        <p className="mt-2 text-[var(--color-text-secondary)]">
          {safeQueryField(outcome.field)}
        </p>
      </ListState>
    );
  }

  if (outcome.kind === "unavailable") {
    return (
      <ListState role="alert">
        <h1 className="text-text text-xl font-semibold">{list.errorTitle}</h1>
        <p className="mt-2 text-[var(--color-text-secondary)]">
          {list.errorBody}
        </p>
        <Link
          className="rounded-control bg-action-primary text-surface hover:bg-action-primary/90 mt-5 inline-flex px-4 py-2 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
          href={toLocaleAwareHref(locale, listHref(locale, query))}
        >
          {list.retry}
        </Link>
      </ListState>
    );
  }

  if (outcome.page.items.length === 0) {
    return (
      <ListState>
        <h1 className="text-text text-xl font-semibold">{list.emptyTitle}</h1>
        <p className="mt-2 text-[var(--color-text-secondary)]">
          {list.emptyBody}
        </p>
        <Link
          className="rounded-control bg-action-primary text-surface hover:bg-action-primary/90 mt-5 inline-flex px-4 py-2 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
          href="/pois"
        >
          {list.clearFilters}
        </Link>
      </ListState>
    );
  }

  const priorityCoverIndex = outcome.page.items.findIndex(
    (poi) => poi.cover !== undefined,
  );

  return (
    <main className="min-h-screen bg-[var(--color-surface-subtle)] pb-12">
      <section className="from-action-primary text-surface bg-gradient-to-r to-[#a3162e] px-4 py-12 sm:px-6 lg:px-8">
        <div className="mx-auto max-w-7xl">
          <p className="text-sm font-medium tracking-wide text-white/80">
            {list.eyebrow}
          </p>
          <h1 className="mt-3 text-3xl font-semibold tracking-tight sm:text-4xl">
            {list.title}
          </h1>
          <p className="mt-4 max-w-2xl text-base leading-7 text-white/90 sm:text-lg">
            {list.intro}
          </p>
        </div>
      </section>

      <section
        className="mx-auto max-w-7xl px-4 py-8 sm:px-6 lg:px-8"
        aria-label={list.eyebrow}
      >
        <form
          action={`/${locale}/pois`}
          className="mb-8 flex items-end gap-3"
          method="get"
        >
          <input name="limit" type="hidden" value={query.limit} />
          <HiddenFilters query={query} />
          <label className="text-text grid gap-1 text-sm font-medium">
            <span className="sr-only">{list.categoryLabel}</span>
            <select
              className="rounded-control border-border bg-surface text-text min-h-10 border px-3 shadow-[var(--shadow-raised)] focus:ring-2 focus:ring-[var(--color-focus-ring)] focus:ring-offset-2 focus:outline-none"
              defaultValue={query.category ?? ""}
              name="category"
            >
              <option value="">{t("category.all")}</option>
              {categories.map((category) => (
                <option key={category} value={category}>
                  {t(`category.${category}`)}
                </option>
              ))}
            </select>
          </label>
          <button
            aria-label={`${list.applyFilters}: ${t("category.all")}`}
            className="rounded-control bg-action-primary text-surface hover:bg-action-primary/90 min-h-10 px-4 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
            type="submit"
          >
            {t("category.all")}
          </button>
        </form>

        <ul
          className="grid grid-cols-1 gap-6 md:grid-cols-2 lg:grid-cols-3"
          role="list"
        >
          {outcome.page.items.map((poi, index) => (
            <li key={poi.id}>
              <article className="group border-border bg-surface overflow-hidden rounded-2xl border shadow-[var(--shadow-raised)] transition duration-300 hover:-translate-y-1 hover:shadow-[var(--shadow-overlay)]">
                <Link
                  className="block focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
                  href={toLocaleAwareHref(
                    locale,
                    canonicalPoiHref(locale, poi.id, poi.name),
                  )}
                >
                  <div className="relative aspect-[3/2] overflow-hidden bg-[var(--color-surface-inverse)]">
                    {poi.cover ? (
                      // API-provided URLs must remain controlled native images; no URL derivation.
                      // eslint-disable-next-line @next/next/no-img-element
                      <img
                        alt={poi.cover.altText}
                        className="h-full w-full object-cover transition-transform duration-700 group-hover:scale-110"
                        fetchPriority={
                          index === priorityCoverIndex ? "high" : "auto"
                        }
                        height={poi.cover.height ?? 800}
                        loading={
                          index === priorityCoverIndex ? "eager" : "lazy"
                        }
                        src={poi.cover.url}
                        width={poi.cover.width ?? 1200}
                      />
                    ) : (
                      <div className="from-action-primary flex h-full items-center justify-center bg-gradient-to-br to-[#a3162e] px-6 text-center text-sm font-medium text-white/90">
                        {list.noImage}
                      </div>
                    )}
                    <div className="absolute inset-0 bg-gradient-to-t from-black/80 via-black/20 to-transparent" />
                    <div className="absolute inset-x-0 bottom-0 p-5">
                      <Badge className="rounded-full" variant="brand">
                        {t(`category.${poi.category}`)}
                      </Badge>
                      <h2 className="mt-3 text-xl font-semibold text-white drop-shadow-sm">
                        {poi.name}
                      </h2>
                    </div>
                  </div>
                  <div className="space-y-3 p-5">
                    <p className="text-sm font-medium text-[var(--color-text-secondary)]">
                      {poi.city.name}
                    </p>
                    {poi.summary ? (
                      <p className="line-clamp-2 text-sm leading-6 text-[var(--color-text-secondary)]">
                        {poi.summary}
                      </p>
                    ) : null}
                    {poi.referencePrice ? (
                      <p className="text-text text-sm font-medium">
                        {list.referencePrice}:{" "}
                        {formatReferencePrice(
                          poi.referencePrice.amount,
                          poi.referencePrice.currency,
                        )}
                      </p>
                    ) : null}
                  </div>
                </Link>
              </article>
            </li>
          ))}
        </ul>

        {outcome.page.nextCursor ? (
          <div className="mt-8 flex justify-center">
            <Link
              className="rounded-control bg-action-primary text-surface hover:bg-action-primary/90 inline-flex px-4 py-2 text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
              href={toLocaleAwareHref(
                locale,
                nextPageHref(locale, query, outcome.page.nextCursor),
              )}
            >
              {list.nextPage}
            </Link>
          </div>
        ) : null}
      </section>
    </main>
  );
}

function HiddenFilters({ query }: { query: PoiListQuery }) {
  return (
    <>
      {query.cityId ? (
        <input name="city" type="hidden" value={query.cityId} />
      ) : null}
      {query.cuisineId ? (
        <input name="cuisine" type="hidden" value={query.cuisineId} />
      ) : null}
      {query.facilityId ? (
        <input name="facility" type="hidden" value={query.facilityId} />
      ) : null}
      {query.latitude !== undefined ? (
        <input name="latitude" type="hidden" value={query.latitude} />
      ) : null}
      {query.longitude !== undefined ? (
        <input name="longitude" type="hidden" value={query.longitude} />
      ) : null}
      {query.radiusMeters !== undefined ? (
        <input name="radiusMeters" type="hidden" value={query.radiusMeters} />
      ) : null}
    </>
  );
}

function ListState({
  children,
  role,
}: Readonly<React.PropsWithChildren<{ role?: "alert" }>>) {
  return (
    <main className="mx-auto flex min-h-[50vh] max-w-7xl items-center px-4 py-12 sm:px-6 lg:px-8">
      <section
        className="border-border bg-surface w-full rounded-[var(--radius-container)] border p-6 shadow-[var(--shadow-raised)]"
        role={role}
      >
        {children}
      </section>
    </main>
  );
}

function listHref(locale: WebLocale, query: PoiListQuery): string {
  return `/${locale}/pois?${serializePoiListQuery(query)}`;
}

function toLocaleAwareHref(locale: WebLocale, href: string): string {
  const localePrefix = `/${locale}`;
  return href.startsWith(localePrefix)
    ? href.slice(localePrefix.length) || "/"
    : href;
}

function safeQueryField(field: string): string {
  return validQueryFields.has(field) ? field : "query";
}

function formatReferencePrice(amount: string, currency: string): string {
  return `${currency}\u00a0${amount}`;
}

PoiList.Loading = function PoiListLoading() {
  const t = useTranslations("Poi.list");

  return (
    <main className="mx-auto flex min-h-[50vh] max-w-7xl items-center px-4 py-12 sm:px-6 lg:px-8">
      <p
        aria-busy="true"
        aria-label={t("loading")}
        className="text-[var(--color-text-secondary)]"
        role="status"
      >
        {t("loading")}
      </p>
    </main>
  );
};
