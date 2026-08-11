"use client";

import { useEffect } from "react";

export interface DirtyNavigationBoundaryOptions {
  confirmNavigation: (destination: string) => boolean;
  dirty: boolean;
  onNavigate: (destination: string) => void;
}

function navigationDestination(event: MouseEvent): string | undefined {
  if (
    event.button !== 0 ||
    event.metaKey ||
    event.ctrlKey ||
    event.shiftKey ||
    event.altKey ||
    !(event.target instanceof Element)
  ) {
    return undefined;
  }

  const anchor = event.target.closest<HTMLAnchorElement>("a[href]");
  if (
    anchor === null ||
    anchor.hasAttribute("download") ||
    (anchor.target !== "" && anchor.target.toLowerCase() !== "_self")
  ) {
    return undefined;
  }

  const rawHref = anchor.getAttribute("href")?.trim();
  if (rawHref === undefined || rawHref === "" || rawHref.startsWith("#")) {
    return undefined;
  }

  const current = new URL(window.location.href);
  const destination = new URL(anchor.href, current);
  if (destination.origin !== current.origin) return undefined;

  if (
    rawHref.includes("#") &&
    destination.pathname === current.pathname &&
    destination.search === current.search
  ) {
    return undefined;
  }

  return `${destination.pathname}${destination.search}${destination.hash}`;
}

export function useDirtyNavigationBoundary({
  confirmNavigation,
  dirty,
  onNavigate,
}: DirtyNavigationBoundaryOptions): void {
  useEffect(() => {
    if (!dirty) return;

    const handleDocumentClick = (event: MouseEvent) => {
      const destination = navigationDestination(event);
      if (destination === undefined) return;

      event.preventDefault();
      event.stopImmediatePropagation();
      if (confirmNavigation(destination)) onNavigate(destination);
    };

    document.addEventListener("click", handleDocumentClick, true);
    return () =>
      document.removeEventListener("click", handleDocumentClick, true);
  }, [confirmNavigation, dirty, onNavigate]);
}
