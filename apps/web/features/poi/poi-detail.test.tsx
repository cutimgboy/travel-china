import { render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it } from "vitest";

import messages from "../../messages/en.json";
import type { PoiDetailPage } from "./model";
import { PoiDetail } from "./poi-detail";

const poiId = "6d1f1f1e-1234-4abc-8def-1234567890ab";
const cityId = "b4fabbcb-1234-4abc-8def-1234567890ab";

const basePage: Omit<PoiDetailPage, "category" | "categoryDetails"> = {
  id: poiId,
  locale: "en",
  name: "Shenzhen Bay Place",
  summary: "A memorable stop by the water.",
  description: "A fuller public description for a planned visit.",
  seoTitle: "Shenzhen Bay Place | Travel China",
  seoDescription: "Plan a visit to Shenzhen Bay Place.",
  city: { id: cityId, name: "Shenzhen" },
  address: "1 Bay Road, Nanshan",
  location: { latitude: 22.5431, longitude: 114.0579 },
  referencePrice: { amount: "88.50", currency: "CNY" },
  cover: {
    mediaAssetId: "cover-id",
    purpose: "cover",
    sortOrder: 0,
    url: "https://media.example/cover.jpg",
    altText: "Shenzhen Bay at dusk",
  },
  sortOrder: 1,
  updatedAt: "2026-08-10T12:00:00Z",
  phone: "+86 755 1234 5678",
  openingPeriods: [
    {
      weekday: 1,
      opensAt: "09:00",
      closesAt: "18:00",
      crossesMidnight: false,
    },
  ],
  media: [
    {
      mediaAssetId: "cover-id",
      purpose: "cover",
      sortOrder: 0,
      url: "https://media.example/cover.jpg",
      altText: "Shenzhen Bay at dusk",
    },
    {
      mediaAssetId: "gallery-one",
      purpose: "gallery",
      sortOrder: 1,
      url: "https://media.example/gallery-1.jpg",
      altText: "A gallery view",
    },
  ],
  facilities: [{ id: "facility-id", code: "wifi", name: "Free Wi-Fi" }],
  bestTimeToVisit: "October to March",
  tips: "Arrive before sunset.",
  freePolicy: "Children under six enter free.",
  collectionHighlights: "Ceramics from the Ming dynasty.",
};

const pages: readonly PoiDetailPage[] = [
  {
    ...basePage,
    category: "attraction",
    categoryDetails: {
      category: "attraction",
      type: { id: "type-id", code: "coast", name: "Coastal landmark" },
      recommendedDurationMinutes: 90,
    },
  },
  {
    ...basePage,
    category: "restaurant",
    categoryDetails: {
      category: "restaurant",
      cuisine: { id: "cuisine-id", code: "cantonese", name: "Cantonese" },
      isHalal: true,
      isVegetarian: true,
      priceRange: 3,
    },
  },
  {
    ...basePage,
    category: "museum",
    categoryDetails: {
      category: "museum",
      type: { id: "type-id", code: "history", name: "History museum" },
      isFree: true,
    },
  },
  {
    ...basePage,
    category: "shopping",
    categoryDetails: {
      category: "shopping",
      shoppingType: { id: "mall-id", code: "mall", name: "Shopping mall" },
      representativeBrands: ["Brand One", "Brand Two"],
      hasDiningArea: true,
      hasParking: true,
    },
  },
  {
    ...basePage,
    category: "experience",
    categoryDetails: {
      category: "experience",
      experienceCategory: {
        id: "experience-id",
        code: "craft",
        name: "Craft workshop",
      },
      durationMinutes: 120,
    },
  },
  {
    ...basePage,
    category: "embassy",
    categoryDetails: {
      category: "embassy",
      countryCode: "US",
      missionType: "embassy",
      phone: "+86 10 1234 5678",
      emergencyPhone: "+86 10 9999 0000",
      website: "https://example.gov/embassy",
      email: "help@example.gov",
      consularHours: "09:00–16:00",
      visaService: true,
      visaAppointmentUrl: "https://example.gov/appointment",
    },
  },
];

function renderDetail(page: PoiDetailPage) {
  return render(
    <NextIntlClientProvider locale="en" messages={messages} timeZone="UTC">
      <PoiDetail locale="en" page={page} />
    </NextIntlClientProvider>,
  );
}

describe("PoiDetail", () => {
  it.each([
    ["attraction", "Coastal landmark", "90 minutes"],
    ["restaurant", "Cantonese", "Price range: 3"],
    ["museum", "History museum", "Free admission"],
    ["shopping", "Shopping mall", "Brand One, Brand Two"],
    ["experience", "Craft workshop", "120 minutes"],
    ["embassy", "US", "Consular services available"],
  ] as const)(
    "renders public shared facts and applicable %s fields",
    (category, firstCategoryFact, secondCategoryFact) => {
      const page = pages.find((candidate) => candidate.category === category)!;
      renderDetail(page);

      expect(
        screen.getByRole("heading", { name: "Shenzhen Bay Place" }),
      ).toBeVisible();
      expect(screen.getAllByText("Shenzhen").at(-1)).toBeVisible();
      expect(screen.getByText("A memorable stop by the water.")).toBeVisible();
      expect(
        screen.getByText("A fuller public description for a planned visit."),
      ).toBeVisible();
      expect(screen.getByText("1 Bay Road, Nanshan")).toBeVisible();
      expect(
        screen.getByRole("heading", { name: "Reference price" }),
      ).toBeVisible();
      expect(screen.getByText(/CNY\s+88\.50/)).toBeVisible();
      expect(screen.getByText("Free Wi-Fi")).toBeVisible();
      expect(screen.getByText(firstCategoryFact)).toBeVisible();
      expect(screen.getByText(secondCategoryFact)).toBeVisible();
    },
  );

  it("uses the approved prototype composition without excluded actions", () => {
    renderDetail(pages[0]!);

    expect(screen.getByRole("main")).toHaveClass(
      "bg-[var(--color-surface-subtle)]",
    );
    expect(screen.getByRole("main").firstElementChild).toHaveClass("max-w-7xl");
    expect(screen.getByLabelText("Gallery")).toHaveClass("h-[360px]");
    expect(screen.getByLabelText("Gallery")).toHaveClass("lg:grid-cols-2");
    expect(screen.getByTestId("detail-layout")).toHaveClass("lg:grid-cols-3");
    expect(screen.getByTestId("detail-content")).toHaveClass("lg:col-span-2");
    expect(screen.getByTestId("detail-aside")).toHaveClass("lg:col-span-1");
    expect(screen.getByText("Overview").closest("section")).toHaveClass(
      "rounded-xl",
      "bg-surface",
    );
    expect(screen.getByText("Address").closest("section")).toHaveClass(
      "sm:grid-cols-2",
    );
    expect(
      screen.queryByRole("button", { name: /favorite|share|map|buy/i }),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByText(/consultation|purchase/i),
    ).not.toBeInTheDocument();
  });

  it("hides optional sections and presents a branded no-media state", () => {
    const {
      summary,
      address,
      phone,
      referencePrice,
      cover,
      bestTimeToVisit,
      tips,
      freePolicy,
      collectionHighlights,
      ...pageWithoutOptionalFacts
    } = pages[0]!;
    expect(summary).toBeDefined();
    expect(address).toBeDefined();
    expect(phone).toBeDefined();
    expect(referencePrice).toBeDefined();
    expect(cover).toBeDefined();
    expect(bestTimeToVisit).toBeDefined();
    expect(tips).toBeDefined();
    expect(freePolicy).toBeDefined();
    expect(collectionHighlights).toBeDefined();
    const page: PoiDetailPage = {
      ...pageWithoutOptionalFacts,
      media: [],
      openingPeriods: [],
      facilities: [],
      categoryDetails: {
        category: "attraction",
        type: { id: "type-id", code: "coast", name: "Coastal landmark" },
      },
    };
    renderDetail(page);

    expect(screen.getByText("No image available")).toBeVisible();
    expect(
      screen.queryByText("A memorable stop by the water."),
    ).not.toBeInTheDocument();
    expect(screen.queryByText("Address")).not.toBeInTheDocument();
    expect(screen.queryByText("Opening hours")).not.toBeInTheDocument();
    expect(screen.queryByText("Facilities")).not.toBeInTheDocument();
    expect(
      screen.queryByRole("heading", { name: "Reference price" }),
    ).not.toBeInTheDocument();
    expect(screen.queryByRole("img")).not.toBeInTheDocument();
  });

  it("warns before safe external embassy links and never renders an embassy rating", () => {
    renderDetail(pages[5]!);

    const website = screen.getByRole("link", { name: "Official website" });
    expect(website).toHaveAttribute("href", "https://example.gov/embassy");
    expect(website).toHaveAttribute("target", "_blank");
    expect(website).toHaveAttribute("rel", "noreferrer");
    expect(
      screen.getByRole("link", { name: "Visa appointment" }),
    ).toHaveAttribute("rel", "noreferrer");
    expect(
      screen
        .getAllByText("External information may change without notice.")
        .at(0),
    ).toBeVisible();
    expect(screen.queryByText(/rating/i)).not.toBeInTheDocument();
  });
});
