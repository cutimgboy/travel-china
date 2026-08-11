"use client";

import Link from "next/link";
import { usePathname } from "next/navigation";

import { adminNavigationSections } from "./admin-navigation";
import { adminShellStyles } from "./admin-shell.styles";

function isActivePath(pathname: string, href: string): boolean {
  return pathname === href || pathname.startsWith(`${href}/`);
}

export function AdminNavigationClient() {
  const pathname = usePathname();

  return (
    <nav aria-label="主导航" className={adminShellStyles.navigation}>
      {adminNavigationSections.map((section) => (
        <section aria-label={section.label} key={section.label}>
          <p className={adminShellStyles.navigationLabel}>{section.label}</p>
          <ul className="mt-2 grid gap-1">
            {section.items.map((item) => {
              if (item.href === undefined) {
                return (
                  <li
                    className={adminShellStyles.navigationItem(false)}
                    key={item.label}
                  >
                    <span>{item.label}</span>
                  </li>
                );
              }

              const active = isActivePath(pathname, item.href);
              return (
                <li key={item.label}>
                  <Link
                    aria-current={active ? "page" : undefined}
                    className={adminShellStyles.navigationItem(active)}
                    data-active={active || undefined}
                    href={item.href}
                  >
                    {item.label}
                  </Link>
                </li>
              );
            })}
          </ul>
        </section>
      ))}
    </nav>
  );
}
