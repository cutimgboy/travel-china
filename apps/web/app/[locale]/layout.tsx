import type { Metadata } from "next";
import { NextIntlClientProvider } from "next-intl";
import { setRequestLocale } from "next-intl/server";
import { notFound } from "next/navigation";

import "../globals.css";
import { WebShell } from "../../features/web-shell/web-shell";
import { isWebLocale, webLocales } from "../../lib/i18n/locales";

export const metadata: Metadata = {
  title: "Travel China",
  description: "Discover places of interest across China.",
};

interface Props extends Readonly<React.PropsWithChildren> {
  params: Promise<{ locale: string }>;
}

export function generateStaticParams() {
  return webLocales.map((locale) => ({ locale }));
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
