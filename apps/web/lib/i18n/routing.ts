import { createNavigation } from "next-intl/navigation";
import { defineRouting } from "next-intl/routing";

import { webLocales } from "./locales";

export const routing = defineRouting({
  locales: webLocales,
  defaultLocale: "en",
  localePrefix: "always",
});

export const { Link, redirect, usePathname, useRouter } =
  createNavigation(routing);
