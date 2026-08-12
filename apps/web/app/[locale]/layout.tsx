import type { Metadata } from "next";
import { NextIntlClientProvider } from "next-intl";
import { getTranslations, setRequestLocale } from "next-intl/server";
import { notFound } from "next/navigation";

import "../globals.css";
import { WebShell } from "../../features/web-shell/web-shell";
import { isWebLocale, webLocales } from "../../lib/i18n/locales";

interface Props extends Readonly<React.PropsWithChildren> {
  params: Promise<{ locale: string }>;
}

interface MetadataProps {
  params: Promise<{ locale: string }>;
}

export function generateStaticParams() {
  return webLocales.map((locale) => ({ locale }));
}

export async function generateMetadata({
  params,
}: MetadataProps): Promise<Metadata> {
  const { locale } = await params;
  if (!isWebLocale(locale)) notFound();
  const t = await getTranslations({ locale, namespace: "Metadata" });

  return {
    title: t("title"),
    description: t("description"),
  };
}

export default async function LocaleLayout({ children, params }: Props) {
  const { locale } = await params;
  if (!isWebLocale(locale)) notFound();

  setRequestLocale(locale);

  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider>
          <WebShell locale={locale}>{children}</WebShell>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
