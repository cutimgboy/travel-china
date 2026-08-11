import Image from "next/image";
import { useFormatter, useTranslations } from "next-intl";

import type {
  PoiCategoryDetails,
  PoiDetailPage,
  PoiMedia,
  PoiOpeningPeriod,
} from "./model";

interface PoiDetailProps {
  locale: string;
  page: PoiDetailPage;
}

export function PoiDetail({ locale, page }: Readonly<PoiDetailProps>) {
  const t = useTranslations("Poi");
  const format = useFormatter();
  const gallery = galleryMedia(page);
  const categoryName = t(`category.${page.category}`);

  return (
    <main className="bg-[var(--color-surface-subtle)] py-8 sm:py-10">
      <div className="mx-auto max-w-7xl px-4 sm:px-6 lg:px-8">
        <a
          className="mb-5 inline-flex text-sm font-medium text-[var(--color-action-primary)] underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
          href={`/${locale}/pois`}
        >
          {t("detail.back")}
        </a>

        <Gallery categoryName={categoryName} media={gallery} page={page} />

        <div
          className="mt-6 grid gap-6 lg:grid-cols-3"
          data-testid="detail-layout"
        >
          <div className="space-y-6 lg:col-span-2" data-testid="detail-content">
            <section className="bg-surface rounded-xl p-6 shadow-[var(--shadow-raised)]">
              <p className="text-sm font-medium text-[var(--color-action-primary)]">
                {categoryName}
              </p>
              <h1 className="mt-2 text-3xl font-bold tracking-tight text-[var(--color-text-primary)] sm:text-4xl">
                {page.name}
              </h1>
              <p className="mt-2 text-base text-[var(--color-text-secondary)]">
                {page.city.name}
              </p>
              {page.summary ? (
                <p className="mt-5 text-lg leading-8 text-[var(--color-text-secondary)]">
                  {page.summary}
                </p>
              ) : null}
            </section>

            <section className="bg-surface rounded-xl p-6 shadow-[var(--shadow-raised)]">
              <h2 className="text-xl font-semibold text-[var(--color-text-primary)]">
                {t("detail.overview")}
              </h2>
              <p className="mt-4 leading-7 text-[var(--color-text-secondary)]">
                {page.description}
              </p>
              {page.bestTimeToVisit || page.tips ? (
                <div className="mt-5 grid gap-4 sm:grid-cols-2">
                  {page.bestTimeToVisit ? (
                    <InfoTile label="Best time to visit">
                      {page.bestTimeToVisit}
                    </InfoTile>
                  ) : null}
                  {page.tips ? (
                    <InfoTile label="Tips">{page.tips}</InfoTile>
                  ) : null}
                </div>
              ) : null}
            </section>

            <CategoryDetails
              details={page.categoryDetails}
              formatNumber={(value) => format.number(value)}
            />
          </div>

          <aside className="space-y-6 lg:col-span-1" data-testid="detail-aside">
            {page.address || page.openingPeriods.length > 0 || page.phone ? (
              <section className="bg-surface grid gap-4 rounded-xl p-6 shadow-[var(--shadow-raised)] sm:grid-cols-2 lg:grid-cols-1">
                {page.address ? (
                  <InfoTile label={t("detail.address")}>
                    {page.address}
                  </InfoTile>
                ) : null}
                {page.openingPeriods.length > 0 ? (
                  <InfoTile label={t("detail.hours")}>
                    <OpeningHours periods={page.openingPeriods} />
                  </InfoTile>
                ) : null}
                {page.phone ? (
                  <InfoTile label="Phone">{page.phone}</InfoTile>
                ) : null}
              </section>
            ) : null}

            {page.referencePrice ? (
              <section className="bg-surface rounded-xl p-6 shadow-[var(--shadow-raised)]">
                <h2 className="text-sm font-medium text-[var(--color-text-secondary)]">
                  {t("detail.referencePrice")}
                </h2>
                <p className="mt-2 text-2xl font-semibold text-[var(--color-text-primary)]">
                  {formatReferencePrice(
                    page.referencePrice.amount,
                    page.referencePrice.currency,
                  )}
                </p>
                <p className="mt-2 text-sm text-[var(--color-text-secondary)]">
                  Reference information only.
                </p>
              </section>
            ) : null}

            {page.facilities.length > 0 ? (
              <section className="bg-surface rounded-xl p-6 shadow-[var(--shadow-raised)]">
                <h2 className="text-lg font-semibold text-[var(--color-text-primary)]">
                  {t("detail.facilities")}
                </h2>
                <ul className="mt-4 flex flex-wrap gap-2">
                  {page.facilities.map((facility) => (
                    <li
                      className="rounded-full bg-[var(--color-surface-subtle)] px-3 py-1 text-sm text-[var(--color-text-secondary)]"
                      key={facility.id}
                    >
                      {facility.name}
                    </li>
                  ))}
                </ul>
              </section>
            ) : null}

            <p className="px-1 text-sm text-[var(--color-text-secondary)]">
              {t("detail.updatedAt")}:{" "}
              {format.dateTime(new Date(page.updatedAt), {
                dateStyle: "medium",
              })}
            </p>
          </aside>
        </div>
      </div>
    </main>
  );
}

function Gallery({
  categoryName,
  media,
  page,
}: Readonly<{
  categoryName: string;
  media: readonly PoiMedia[];
  page: PoiDetailPage;
}>) {
  const t = useTranslations("Poi");
  const visibleMedia = media.slice(0, 5);
  const dominant = visibleMedia[0];
  const thumbnails = visibleMedia.slice(1);

  if (!dominant) {
    return (
      <section
        aria-label={t("detail.gallery")}
        className="flex h-[360px] items-end rounded-xl bg-gradient-to-br from-[var(--color-action-primary)] to-[#751124] p-6 shadow-[var(--shadow-raised)]"
      >
        <div>
          <p className="text-sm font-medium text-white/80">{categoryName}</p>
          <p className="mt-2 text-2xl font-semibold text-white">{page.name}</p>
          <p className="mt-3 text-sm text-white/80">No image available</p>
        </div>
      </section>
    );
  }

  return (
    <section
      aria-label={t("detail.gallery")}
      className="grid h-[360px] overflow-hidden rounded-xl bg-[var(--color-surface-muted)] shadow-[var(--shadow-raised)] lg:grid-cols-2"
    >
      <div className="relative min-h-0 overflow-hidden">
        <Image
          alt={dominant.altText}
          className="h-full w-full object-cover"
          fill
          fetchPriority="high"
          sizes="(min-width: 1024px) 50vw, 100vw"
          src={dominant.url}
          unoptimized
        />
        <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/75 to-transparent px-6 pt-20 pb-6 text-white">
          <p className="text-sm font-medium text-white/80">{categoryName}</p>
          <p className="mt-1 text-2xl font-semibold">{page.name}</p>
          <p className="mt-1 text-sm text-white/80">{page.city.name}</p>
        </div>
      </div>
      <div className="grid grid-cols-2 gap-px bg-[var(--color-surface-muted)]">
        {thumbnails.map((item) => (
          <div className="relative min-h-0" key={item.mediaAssetId}>
            <Image
              alt={item.altText}
              className="object-cover"
              fill
              loading="lazy"
              sizes="(min-width: 1024px) 25vw, 50vw"
              src={item.url}
              unoptimized
            />
          </div>
        ))}
      </div>
    </section>
  );
}

function CategoryDetails({
  details,
  formatNumber,
}: Readonly<{
  details: PoiCategoryDetails;
  formatNumber(value: number): string;
}>) {
  const t = useTranslations("Poi");
  const content = categoryDetailContent(details, formatNumber);

  return (
    <section className="bg-surface rounded-xl p-6 shadow-[var(--shadow-raised)]">
      <h2 className="text-xl font-semibold text-[var(--color-text-primary)]">
        {t("detail.categoryDetails")}
      </h2>
      <dl className="mt-4 grid gap-4 sm:grid-cols-2">{content}</dl>
    </section>
  );
}

function categoryDetailContent(
  details: PoiCategoryDetails,
  formatNumber: (value: number) => string,
) {
  switch (details.category) {
    case "attraction":
      return (
        <>
          <DetailTile label="Type">{details.type.name}</DetailTile>
          {details.recommendedDurationMinutes !== undefined ? (
            <DetailTile label="Recommended duration">
              {formatNumber(details.recommendedDurationMinutes)} minutes
            </DetailTile>
          ) : null}
        </>
      );
    case "restaurant":
      return (
        <>
          <DetailTile label="Cuisine">{details.cuisine.name}</DetailTile>
          {details.priceRange !== undefined ? (
            <DetailTile label="Price range">
              Price range: {formatNumber(details.priceRange)}
            </DetailTile>
          ) : null}
          {details.isHalal ? (
            <DetailTile label="Dietary">Halal available</DetailTile>
          ) : null}
          {details.isVegetarian ? (
            <DetailTile label="Dietary">
              Vegetarian options available
            </DetailTile>
          ) : null}
        </>
      );
    case "museum":
      return (
        <>
          <DetailTile label="Type">{details.type.name}</DetailTile>
          <DetailTile label="Admission">
            {details.isFree ? "Free admission" : "Paid admission"}
          </DetailTile>
        </>
      );
    case "shopping":
      return (
        <>
          <DetailTile label="Shopping type">
            {details.shoppingType.name}
          </DetailTile>
          {details.representativeBrands.length > 0 ? (
            <DetailTile label="Representative brands">
              {details.representativeBrands.join(", ")}
            </DetailTile>
          ) : null}
          {details.hasDiningArea ? (
            <DetailTile label="Amenities">Dining area</DetailTile>
          ) : null}
          {details.hasParking ? (
            <DetailTile label="Amenities">Parking</DetailTile>
          ) : null}
        </>
      );
    case "experience":
      return (
        <>
          <DetailTile label="Experience category">
            {details.experienceCategory.name}
          </DetailTile>
          {details.durationMinutes !== undefined ? (
            <DetailTile label="Duration">
              {formatNumber(details.durationMinutes)} minutes
            </DetailTile>
          ) : null}
        </>
      );
    case "embassy":
      return (
        <>
          <DetailTile label="Country">{details.countryCode}</DetailTile>
          <DetailTile label="Mission type">{details.missionType}</DetailTile>
          {details.phone ? (
            <DetailTile label="Phone">{details.phone}</DetailTile>
          ) : null}
          {details.emergencyPhone ? (
            <DetailTile label="Emergency phone">
              {details.emergencyPhone}
            </DetailTile>
          ) : null}
          {details.email ? (
            <DetailTile label="Email">{details.email}</DetailTile>
          ) : null}
          {details.consularHours ? (
            <DetailTile label="Consular hours">
              {details.consularHours}
            </DetailTile>
          ) : null}
          <DetailTile label="Visa service">
            {details.visaService
              ? "Consular services available"
              : "No visa service"}
          </DetailTile>
          {details.website ? (
            <ExternalLink href={details.website} label="Official website" />
          ) : null}
          {details.visaAppointmentUrl ? (
            <ExternalLink
              href={details.visaAppointmentUrl}
              label="Visa appointment"
            />
          ) : null}
        </>
      );
    default:
      return assertNever(details);
  }
}

function DetailTile({
  children,
  label,
}: Readonly<React.PropsWithChildren<{ label: string }>>) {
  return (
    <div className="rounded-lg bg-[var(--color-surface-subtle)] p-4">
      <dt className="text-sm text-[var(--color-text-secondary)]">{label}</dt>
      <dd className="mt-1 font-medium text-[var(--color-text-primary)]">
        {children}
      </dd>
    </div>
  );
}

function ExternalLink({
  href,
  label,
}: Readonly<{ href: string; label: string }>) {
  const t = useTranslations("Poi");
  return (
    <DetailTile label={label}>
      <a
        className="text-[var(--color-action-primary)] underline underline-offset-4 focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
        href={href}
        rel="noreferrer"
        target="_blank"
      >
        {label}
      </a>
      <span className="mt-2 block text-sm font-normal text-[var(--color-text-secondary)]">
        {t("detail.externalWarning")}
      </span>
    </DetailTile>
  );
}

function InfoTile({
  children,
  label,
}: Readonly<React.PropsWithChildren<{ label: string }>>) {
  return (
    <div>
      <h2 className="text-sm font-medium text-[var(--color-text-secondary)]">
        {label}
      </h2>
      <div className="mt-1 text-[var(--color-text-primary)]">{children}</div>
    </div>
  );
}

function OpeningHours({
  periods,
}: Readonly<{ periods: readonly PoiOpeningPeriod[] }>) {
  return (
    <ul className="space-y-1">
      {periods.map((period) => (
        <li key={`${period.weekday}-${period.opensAt}-${period.closesAt}`}>
          {weekdayName(period.weekday)}: {period.opensAt}–{period.closesAt}
          {period.crossesMidnight ? " (+1)" : ""}
        </li>
      ))}
    </ul>
  );
}

function galleryMedia(page: PoiDetailPage): readonly PoiMedia[] {
  const unique = new Map<string, PoiMedia>();
  for (const media of [page.cover, ...page.media]) {
    if (media) unique.set(media.mediaAssetId, media);
  }
  return [...unique.values()].sort(
    (left, right) =>
      Number(right.purpose === "cover") - Number(left.purpose === "cover") ||
      left.sortOrder - right.sortOrder,
  );
}

function weekdayName(weekday: number): string {
  return (
    [
      "Sunday",
      "Monday",
      "Tuesday",
      "Wednesday",
      "Thursday",
      "Friday",
      "Saturday",
    ][weekday] ?? "Day"
  );
}

function formatReferencePrice(amount: string, currency: string): string {
  return `${currency}\u00a0${amount}`;
}

function assertNever(value: never): never {
  throw new Error(`Unhandled POI category: ${JSON.stringify(value)}`);
}
