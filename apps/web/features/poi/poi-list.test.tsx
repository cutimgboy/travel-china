import { render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it, vi } from "vitest";

import messages from "../../messages/en.json";
import type { PoiListOutcome, PoiListQuery } from "./model";
import { PoiList } from "./poi-list";
import { parsePoiListQuery } from "./query";

vi.mock("../../lib/i18n/routing", () => ({
  Link: ({
    children,
    href,
    ...props
  }: {
    children: React.ReactNode;
    href: string;
  }) => (
    <a href={`/en${href}`} {...props}>
      {children}
    </a>
  ),
}));

const poiId = "6d1f1f1e-1234-4abc-8def-1234567890ab";
const cityId = "b4fabbcb-1234-4abc-8def-1234567890ab";
const cuisineId = "e4fabbcb-1234-4abc-8def-1234567890ab";
const facilityId = "dcdc0a0a-1234-4abc-8def-1234567890ab";

const query: PoiListQuery = {
  limit: 20,
  cityId,
  category: "restaurant",
  cuisineId,
  facilityId,
  latitude: 22.5431,
  longitude: 114.0579,
  radiusMeters: 1000,
};

const queryWithoutCategory: PoiListQuery = {
  limit: 20,
  cityId,
  cuisineId,
  facilityId,
  latitude: 22.5431,
  longitude: 114.0579,
  radiusMeters: 1000,
};

const ready: PoiListOutcome = {
  kind: "ready",
  page: {
    limit: 20,
    nextCursor: "cursor-two",
    items: [
      {
        id: poiId,
        category: "restaurant",
        locale: "en",
        name: "Shenzhen Bay Restaurant",
        summary: "Sea views and Cantonese classics.",
        city: { id: cityId, name: "Shenzhen" },
        referencePrice: { amount: "88.50", currency: "CNY" },
        cover: {
          mediaAssetId: "cover-id",
          purpose: "cover",
          sortOrder: 0,
          url: "https://media.example/shenzhen-bay.jpg",
          width: 1200,
          height: 800,
          altText: "Shenzhen Bay Restaurant at dusk",
        },
        sortOrder: 1,
        updatedAt: "2026-08-10T12:00:00Z",
      },
    ],
  },
};

function renderList(outcome: PoiListOutcome, listQuery = query) {
  return render(
    <NextIntlClientProvider locale="en" messages={messages}>
      <PoiList locale="en" outcome={outcome} query={listQuery} />
    </NextIntlClientProvider>,
  );
}

describe("PoiList", () => {
  it("renders public card facts with the canonical detail link and priority cover", () => {
    renderList(ready);

    expect(
      screen.getByRole("link", { name: /Shenzhen Bay Restaurant/i }),
    ).toHaveAttribute("href", `/en/pois/Shenzhen-Bay-Restaurant-${poiId}`);
    expect(screen.getAllByText("Restaurants").at(-1)).toBeVisible();
    expect(screen.getByText("Shenzhen")).toBeVisible();
    expect(screen.getByText("Sea views and Cantonese classics.")).toBeVisible();
    expect(
      screen.getByText(
        (_, element) =>
          element?.tagName === "P" &&
          element.textContent === "Reference price: CNY 88.50",
      ),
    ).toBeVisible();
    expect(
      screen.getByRole("img", { name: "Shenzhen Bay Restaurant at dusk" }),
    ).toHaveAttribute("src", "https://media.example/shenzhen-bay.jpg");
    expect(
      screen.getByRole("img", { name: "Shenzhen Bay Restaurant at dusk" }),
    ).toHaveAttribute("fetchpriority", "high");
  });

  it("renders branded no-image card state when public media is absent", () => {
    const { cover, ...itemWithoutCover } = ready.page.items[0]!;
    expect(cover).toBeDefined();
    renderList({
      kind: "ready",
      page: {
        limit: 20,
        items: [itemWithoutCover],
      },
    });

    expect(screen.getByText("No image available")).toBeVisible();
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
  });

  it("offers only the six fixed POI categories as visible filters", () => {
    renderList(ready);

    expect(
      screen.getByRole("combobox", { name: "Category" }),
    ).toHaveTextContent(
      "All placesAttractionsRestaurantsMuseumsShoppingExperiencesEmbassies",
    );
    expect(
      screen.getByRole("button", { name: "Apply filters: All places" }),
    ).toHaveTextContent("All places");
    expect(
      screen.queryByLabelText(/city|cuisine|facility/i),
    ).not.toBeInTheDocument();
  });

  it("lets the All category form submission clear the category without invalidating other filters", () => {
    renderList(ready, queryWithoutCategory);

    const form = screen.getByRole("combobox").closest("form");
    expect(form).not.toBeNull();
    const submitted = formSearchParams(form!);
    expect(submitted.get("category")).toBe("");
    expect(parsePoiListQuery(submitted)).toEqual({
      kind: "ready",
      query: {
        limit: 20,
        cityId,
        cuisineId,
        facilityId,
        latitude: 22.5431,
        longitude: 114.0579,
        radiusMeters: 1000,
      },
    });
  });

  it("drops a stale cursor when the category GET form retains the other validated filters", () => {
    renderList(ready, { ...query, cursor: "stale-cursor" });

    const form = screen.getByRole("combobox").closest("form");
    expect(form).not.toBeNull();
    const submitted = formSearchParams(form!);
    expect(submitted.has("cursor")).toBe(false);
    expect(submitted.toString()).toBe(
      `limit=20&city=${cityId}&cuisine=${cuisineId}&facility=${facilityId}&latitude=22.5431&longitude=114.0579&radiusMeters=1000&category=restaurant`,
    );
  });

  it("preserves filters while replacing the cursor for the next page", () => {
    renderList(ready);

    expect(screen.getByRole("link", { name: "Next page" })).toHaveAttribute(
      "href",
      `/en/pois?limit=20&cursor=cursor-two&city=${cityId}&category=restaurant&cuisine=${cuisineId}&facility=${facilityId}&latitude=22.5431&longitude=114.0579&radiusMeters=1000`,
    );
  });

  it("renders an accessible loading state", () => {
    renderList({ kind: "ready", page: { limit: 20, items: [] } });
    render(
      <NextIntlClientProvider locale="en" messages={messages}>
        <PoiList.Loading />
      </NextIntlClientProvider>,
    );

    expect(
      screen.getByRole("status", { name: "Loading places…" }),
    ).toHaveAttribute("aria-busy", "true");
  });

  it("prioritizes the first actual public cover when an earlier card has no image", () => {
    const { cover: firstCover, ...noCover } = ready.page.items[0]!;
    expect(firstCover).toBeDefined();
    const coveredSecondItem = {
      ...ready.page.items[0]!,
      id: "11111111-1234-4abc-8def-1234567890ab",
      name: "Second place with a cover",
      cover: {
        ...firstCover!,
        mediaAssetId: "second-cover-id",
        url: "https://media.example/second-cover.jpg",
        altText: "Second place cover",
      },
    };

    renderList({
      kind: "ready",
      page: { limit: 20, items: [noCover, coveredSecondItem] },
    });

    expect(screen.getByText("No image available")).toBeVisible();
    expect(
      screen.getByRole("img", { name: "Second place cover" }),
    ).toHaveAttribute("fetchpriority", "high");
    expect(
      screen.getByRole("img", { name: "Second place cover" }),
    ).toHaveAttribute("loading", "eager");
  });

  it("keeps a clear-filters route when no places match", () => {
    renderList({ kind: "ready", page: { limit: 20, items: [] } });

    expect(
      screen.getByRole("heading", { name: "No places found" }),
    ).toBeVisible();
    expect(screen.getByRole("link", { name: "Clear filters" })).toHaveAttribute(
      "href",
      "/en/pois",
    );
  });

  it("names the invalid field without reflecting unsafe query text", () => {
    renderList({ kind: "invalid-query", field: "category" });

    expect(screen.getByText(/category/i)).toBeVisible();
    expect(
      screen.queryByText("<script>alert(1)</script>"),
    ).not.toBeInTheDocument();
  });

  it("offers an accessible GET retry that preserves the active query", () => {
    renderList({ kind: "unavailable", retryable: true });

    expect(screen.getByRole("alert")).toHaveTextContent(
      "Places are unavailable",
    );
    expect(screen.getByRole("link", { name: "Try again" })).toHaveAttribute(
      "href",
      `/en/pois?limit=20&city=${cityId}&category=restaurant&cuisine=${cuisineId}&facility=${facilityId}&latitude=22.5431&longitude=114.0579&radiusMeters=1000`,
    );
  });

  it("keeps the approved red banner and image-card visual contract", () => {
    renderList(ready);

    expect(screen.getByRole("main")).toHaveClass(
      "bg-[var(--color-surface-subtle)]",
    );
    expect(
      screen.getByText("Discover China, one place at a time").parentElement
        ?.parentElement,
    ).toHaveClass("bg-gradient-to-r", "from-action-primary", "to-[#a3162e]");
    expect(
      screen.getByText("Discover China, one place at a time").closest("div"),
    ).toHaveClass("max-w-7xl");
    expect(screen.getByRole("list")).toHaveClass(
      "grid-cols-1",
      "md:grid-cols-2",
      "lg:grid-cols-3",
    );
    const card = screen.getByRole("article");
    expect(card).toHaveClass("group", "rounded-2xl", "hover:-translate-y-1");
    expect(
      screen.getByRole("img", { name: "Shenzhen Bay Restaurant at dusk" }),
    ).toHaveClass("group-hover:scale-110");
    expect(
      screen.getByRole("link", { name: /Shenzhen Bay Restaurant/i }),
    ).toHaveClass("focus-visible:ring-2");
  });
});

function formSearchParams(form: HTMLFormElement): URLSearchParams {
  const params = new URLSearchParams();
  new FormData(form).forEach((value, key) => {
    if (typeof value === "string") params.append(key, value);
  });
  return params;
}
