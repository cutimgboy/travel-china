import Image from "next/image";
import { useFormatter, useTranslations } from "next-intl";

import type { WebLocale } from "../../lib/i18n/locales";
import { Link } from "../../lib/i18n/routing";
import type {
  PoiCategoryDetails,
  PoiDetailPage,
  PoiMedia,
  PoiOpeningPeriod,
} from "./model";

interface PoiDetailProps {
  locale: WebLocale;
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
        <nav aria-label={t("detail.breadcrumb")}>
          <Link
            className="mb-5 inline-flex text-sm font-medium text-[var(--color-action-primary)] underline-offset-4 hover:underline focus-visible:ring-2 focus-visible:ring-[var(--color-focus-ring)] focus-visible:ring-offset-2 focus-visible:outline-none"
            href="/pois"
            locale={locale}
          >
            {t("detail.back")}
          </Link>
        </nav>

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
              {page.bestTimeToVisit ||
              page.tips ||
              page.freePolicy ||
              page.collectionHighlights ? (
                <div className="mt-5 grid gap-4 sm:grid-cols-2">
                  {page.bestTimeToVisit ? (
                    <InfoTile label={t("detail.bestTimeToVisit")}>
                      {page.bestTimeToVisit}
                    </InfoTile>
                  ) : null}
                  {page.tips ? (
                    <InfoTile label={t("detail.tips")}>{page.tips}</InfoTile>
                  ) : null}
                  {page.freePolicy ? (
                    <InfoTile label={t("detail.freePolicy")}>
                      {page.freePolicy}
                    </InfoTile>
                  ) : null}
                  {page.collectionHighlights ? (
                    <InfoTile label={t("detail.collectionHighlights")}>
                      {page.collectionHighlights}
                    </InfoTile>
                  ) : null}
                </div>
              ) : null}
            </section>

            <CategoryDetails details={page.categoryDetails} />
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
                  <InfoTile label={t("detail.phone")}>{page.phone}</InfoTile>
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
                    format,
                    page.referencePrice.amount,
                    page.referencePrice.currency,
                  )}
                </p>
                <p className="mt-2 text-sm text-[var(--color-text-secondary)]">
                  {t("detail.referenceDisclaimer")}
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
        className="from-action-primary to-action-primary/70 flex h-[360px] items-end rounded-xl bg-gradient-to-br p-6 shadow-[var(--shadow-raised)]"
      >
        <div>
          <p className="text-sm font-medium text-white/80">{categoryName}</p>
          <p className="mt-2 text-2xl font-semibold text-white">{page.name}</p>
          <p className="mt-3 text-sm text-white/80">{t("detail.noImage")}</p>
        </div>
      </section>
    );
  }

  if (thumbnails.length === 0) {
    return (
      <section
        aria-label={t("detail.gallery")}
        className="relative h-[360px] overflow-hidden rounded-xl bg-[var(--color-surface-muted)] shadow-[var(--shadow-raised)]"
      >
        <DominantImage
          categoryName={categoryName}
          media={dominant}
          page={page}
        />
      </section>
    );
  }

  return (
    <section
      aria-label={t("detail.gallery")}
      className="grid h-[360px] grid-cols-2 overflow-hidden rounded-xl bg-[var(--color-surface-muted)] shadow-[var(--shadow-raised)] sm:grid-cols-[3fr_2fr]"
    >
      <DominantImage categoryName={categoryName} media={dominant} page={page} />
      <div
        className={`grid ${thumbnailGridClass(thumbnails.length)} gap-px bg-[var(--color-surface-muted)]`}
        data-testid="gallery-thumbnails"
      >
        {thumbnails.map((item, index) => {
          const spansLastGap = thumbnails.length === 3 && index === 2;
          return (
            <div
              className={`relative min-h-0 ${spansLastGap ? "col-span-2" : "col-span-1"}`}
              data-testid="gallery-thumbnail"
              key={item.mediaAssetId}
            >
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
          );
        })}
      </div>
    </section>
  );
}

function DominantImage({
  categoryName,
  media,
  page,
}: Readonly<{
  categoryName: string;
  media: PoiMedia;
  page: PoiDetailPage;
}>) {
  return (
    <div className="relative h-full min-h-0 overflow-hidden">
      <Image
        alt={media.altText}
        className="h-full w-full object-cover"
        fill
        fetchPriority="high"
        sizes="(min-width: 1024px) 60vw, 100vw"
        src={media.url}
        unoptimized
      />
      <div className="absolute inset-x-0 bottom-0 bg-gradient-to-t from-black/75 to-transparent px-6 pt-20 pb-6 text-white">
        <p className="text-sm font-medium text-white/80">{categoryName}</p>
        <p className="mt-1 text-2xl font-semibold">{page.name}</p>
        <p className="mt-1 text-sm text-white/80">{page.city.name}</p>
      </div>
    </div>
  );
}

function thumbnailGridClass(count: number): string {
  return count <= 2 ? "grid-cols-1" : "grid-cols-2";
}

function CategoryDetails({
  details,
}: Readonly<{ details: PoiCategoryDetails }>) {
  const t = useTranslations("Poi");

  return (
    <section className="bg-surface rounded-xl p-6 shadow-[var(--shadow-raised)]">
      <h2 className="text-xl font-semibold text-[var(--color-text-primary)]">
        {t("detail.categoryDetails")}
      </h2>
      <dl className="mt-4 grid gap-4 sm:grid-cols-2">
        <CategoryDetailContent details={details} />
      </dl>
    </section>
  );
}

function CategoryDetailContent({
  details,
}: Readonly<{ details: PoiCategoryDetails }>) {
  const t = useTranslations("Poi.detail");
  switch (details.category) {
    case "attraction":
      return (
        <>
          <DetailTile label={t("type")}>{details.type.name}</DetailTile>
          {details.recommendedDurationMinutes !== undefined ? (
            <DetailTile label={t("recommendedDuration")}>
              {t("minutes", {
                minutes: details.recommendedDurationMinutes,
              })}
            </DetailTile>
          ) : null}
        </>
      );
    case "restaurant":
      return (
        <>
          <DetailTile label={t("cuisine")}>{details.cuisine.name}</DetailTile>
          {details.priceRange !== undefined ? (
            <DetailTile label={t("priceRange")}>
              {t("number", { value: details.priceRange })}
            </DetailTile>
          ) : null}
          {details.isHalal !== undefined ? (
            <DetailTile label={t("halal")}>
              {t(details.isHalal ? "yes" : "no")}
            </DetailTile>
          ) : null}
          {details.isVegetarian !== undefined ? (
            <DetailTile label={t("vegetarian")}>
              {t(details.isVegetarian ? "yes" : "no")}
            </DetailTile>
          ) : null}
        </>
      );
    case "museum":
      return (
        <>
          <DetailTile label={t("type")}>{details.type.name}</DetailTile>
          <DetailTile label={t("admission")}>
            {t(details.isFree ? "freeAdmission" : "paidAdmission")}
          </DetailTile>
        </>
      );
    case "shopping":
      return (
        <>
          <DetailTile label={t("shoppingType")}>
            {details.shoppingType.name}
          </DetailTile>
          {details.representativeBrands.length > 0 ? (
            <DetailTile label={t("representativeBrands")}>
              {details.representativeBrands.join(", ")}
            </DetailTile>
          ) : null}
          {details.hasDiningArea !== undefined ? (
            <DetailTile label={t("diningArea")}>
              {t(details.hasDiningArea ? "yes" : "no")}
            </DetailTile>
          ) : null}
          {details.hasParking !== undefined ? (
            <DetailTile label={t("parking")}>
              {t(details.hasParking ? "yes" : "no")}
            </DetailTile>
          ) : null}
        </>
      );
    case "experience":
      return (
        <>
          <DetailTile label={t("experienceCategory")}>
            {details.experienceCategory.name}
          </DetailTile>
          {details.durationMinutes !== undefined ? (
            <DetailTile label={t("duration")}>
              {t("minutes", { minutes: details.durationMinutes })}
            </DetailTile>
          ) : null}
        </>
      );
    case "embassy":
      return (
        <>
          <DetailTile label={t("country")}>{details.countryCode}</DetailTile>
          <DetailTile label={t("missionType")}>
            {t(missionTypeKey(details.missionType))}
          </DetailTile>
          {details.phone ? (
            <DetailTile label={t("phone")}>{details.phone}</DetailTile>
          ) : null}
          {details.emergencyPhone ? (
            <DetailTile label={t("emergencyPhone")}>
              {details.emergencyPhone}
            </DetailTile>
          ) : null}
          {details.email ? (
            <DetailTile label={t("email")}>{details.email}</DetailTile>
          ) : null}
          {details.consularHours ? (
            <DetailTile label={t("consularHours")}>
              {details.consularHours}
            </DetailTile>
          ) : null}
          <DetailTile label={t("visaService")}>
            {t(details.visaService ? "yes" : "no")}
          </DetailTile>
          {details.website ? (
            <ExternalLink href={details.website} label={t("officialWebsite")} />
          ) : null}
          {details.visaAppointmentUrl ? (
            <ExternalLink
              href={details.visaAppointmentUrl}
              label={t("visaAppointment")}
            />
          ) : null}
        </>
      );
    default:
      return assertNever(details);
  }
}

function missionTypeKey(
  missionType: Extract<
    PoiCategoryDetails,
    { category: "embassy" }
  >["missionType"],
): "missionEmbassy" | "missionConsulate" | "missionConsulateGeneral" {
  switch (missionType) {
    case "embassy":
      return "missionEmbassy";
    case "consulate":
      return "missionConsulate";
    case "consulate_general":
      return "missionConsulateGeneral";
    default:
      return assertNever(missionType);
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
  const format = useFormatter();
  const t = useTranslations("Poi.detail");
  return (
    <ul className="space-y-1">
      {periods.map((period) => (
        <li key={`${period.weekday}-${period.opensAt}-${period.closesAt}`}>
          {t("openingPeriod", {
            weekday: format.dateTime(weekdayDate(period.weekday), {
              weekday: "long",
              timeZone: "UTC",
            }),
            opensAt: period.opensAt,
            closesAt: period.closesAt,
            suffix: period.crossesMidnight ? t("nextDay") : "",
          })}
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

function weekdayDate(weekday: number): Date {
  if (weekday < 1 || weekday > 7) {
    throw new Error(`Invalid public POI weekday: ${weekday}`);
  }
  return new Date(Date.UTC(2024, 0, weekday));
}

function formatReferencePrice(
  format: ReturnType<typeof useFormatter>,
  amount: string,
  currency: string,
): string {
  const decimals = amount.includes(".") ? amount.split(".")[1]!.length : 0;
  return format.number(Number(amount), {
    style: "currency",
    currency,
    minimumFractionDigits: decimals,
    maximumFractionDigits: decimals,
  });
}

function assertNever(value: never): never {
  throw new Error(`Unhandled POI category: ${JSON.stringify(value)}`);
}
