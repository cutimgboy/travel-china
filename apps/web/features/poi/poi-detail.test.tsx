import { render, screen } from "@testing-library/react";
import { NextIntlClientProvider } from "next-intl";
import { describe, expect, it, vi } from "vitest";

import messages from "../../messages/en.json";
import zhMessages from "../../messages/zh-CN.json";
import type { WebLocale } from "../../lib/i18n/locales";
import type { PoiDetailPage } from "./model";
import { PoiDetail } from "./poi-detail";

vi.mock("../../lib/i18n/routing", () => ({
  Link: ({
    children,
    href,
    locale,
    ...props
  }: {
    children: React.ReactNode;
    href: string;
    locale: string;
  }) => (
    <a href={`/${locale}${href}`} {...props}>
      {children}
    </a>
  ),
}));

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
    {
      mediaAssetId: "gallery-two",
      purpose: "gallery",
      sortOrder: 2,
      url: "https://media.example/gallery-2.jpg",
      altText: "A second gallery view",
    },
    {
      mediaAssetId: "gallery-three",
      purpose: "gallery",
      sortOrder: 3,
      url: "https://media.example/gallery-3.jpg",
      altText: "A third gallery view",
    },
    {
      mediaAssetId: "gallery-four",
      purpose: "gallery",
      sortOrder: 4,
      url: "https://media.example/gallery-4.jpg",
      altText: "A fourth gallery view",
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
      isHalal: false,
      isVegetarian: false,
      priceRange: 3,
    },
  },
  {
    ...basePage,
    category: "museum",
    categoryDetails: {
      category: "museum",
      type: { id: "type-id", code: "history", name: "History museum" },
      isFree: false,
    },
  },
  {
    ...basePage,
    category: "shopping",
    categoryDetails: {
      category: "shopping",
      shoppingType: { id: "mall-id", code: "mall", name: "Shopping mall" },
      representativeBrands: ["Brand One", "Brand Two"],
      hasDiningArea: false,
      hasParking: false,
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
      visaService: false,
      visaAppointmentUrl: "https://example.gov/appointment",
    },
  },
];

function renderDetail(
  page: PoiDetailPage,
  locale: WebLocale = "en",
  catalog: typeof messages = messages,
) {
  return render(
    <NextIntlClientProvider locale={locale} messages={catalog} timeZone="UTC">
      <PoiDetail locale={locale} page={page} />
    </NextIntlClientProvider>,
  );
}

describe("PoiDetail", () => {
  it.each([
    [
      "attraction",
      [
        ["Type", "Coastal landmark"],
        ["Recommended duration", "90 minutes"],
      ],
    ],
    [
      "restaurant",
      [
        ["Cuisine", "Cantonese"],
        ["Price range", "3"],
        ["Halal", "No"],
        ["Vegetarian", "No"],
      ],
    ],
    [
      "museum",
      [
        ["Type", "History museum"],
        ["Admission", "Paid admission"],
      ],
    ],
    [
      "shopping",
      [
        ["Shopping type", "Shopping mall"],
        ["Representative brands", "Brand One, Brand Two"],
        ["Dining area", "No"],
        ["Parking", "No"],
      ],
    ],
    [
      "experience",
      [
        ["Experience category", "Craft workshop"],
        ["Duration", "120 minutes"],
      ],
    ],
    [
      "embassy",
      [
        ["Country", "US"],
        ["Mission type", "Embassy"],
        ["Phone", "+86 10 1234 5678"],
        ["Emergency phone", "+86 10 9999 0000"],
        ["Email", "help@example.gov"],
        ["Consular hours", "09:00–16:00"],
        ["Visa service", "No"],
      ],
    ],
  ] as const)(
    "renders public shared facts and applicable %s fields",
    (category, categoryFacts) => {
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
      expect(
        screen.getByText(
          new Intl.NumberFormat("en", {
            style: "currency",
            currency: "CNY",
          }).format(88.5),
        ),
      ).toBeVisible();
      expect(screen.getByText("Free Wi-Fi")).toBeVisible();
      expect(screen.getByText("Children under six enter free.")).toBeVisible();
      expect(screen.getByText("Ceramics from the Ming dynasty.")).toBeVisible();
      for (const [label, value] of categoryFacts) {
        const term = screen
          .getAllByText(label)
          .find((candidate) => candidate.tagName === "DT");
        expect(term).toBeDefined();
        expect(term!.closest("div")).toHaveTextContent(value);
      }
    },
  );

  it("uses the approved prototype composition without excluded actions", () => {
    renderDetail(pages[0]!);

    expect(screen.getByRole("main")).toHaveClass(
      "bg-[var(--color-surface-subtle)]",
    );
    expect(screen.getByRole("main").firstElementChild).toHaveClass("max-w-7xl");
    const gallery = screen.getByLabelText("Gallery");
    expect(gallery).toHaveClass("h-[360px]");
    expect(gallery).toHaveClass("grid-cols-2", "sm:grid-cols-[3fr_2fr]");
    expect(screen.getAllByRole("img")).toHaveLength(5);
    expect(
      screen.getByRole("img", { name: "A fourth gallery view" }),
    ).toBeVisible();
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
    expect(
      screen.getByRole("navigation", { name: "Breadcrumb" }),
    ).toBeVisible();
    expect(
      screen.getByRole("link", { name: "Back to places" }),
    ).toHaveAttribute("href", "/en/pois");
  });

  it("uses a full-width gallery with no empty thumbnail pane for one image", () => {
    renderDetail({ ...pages[0]!, media: [basePage.media[0]!] });

    const gallery = screen.getByLabelText("Gallery");
    const image = screen.getByRole("img", { name: "Shenzhen Bay at dusk" });
    expect(gallery).not.toHaveClass("grid-cols-2");
    expect(gallery).not.toHaveClass("sm:grid-cols-[3fr_2fr]");
    expect(screen.getAllByRole("img")).toHaveLength(1);
    expect(image).toBeVisible();
    expect(image.parentElement).toHaveClass("h-full");
    expect(screen.queryByTestId("gallery-thumbnails")).not.toBeInTheDocument();
  });

  it.each([
    [2, "grid-cols-1", false],
    [3, "grid-cols-1", false],
    [4, "grid-cols-2", true],
    [5, "grid-cols-2", false],
  ] as const)(
    "fills the adaptive mosaic without empty gaps for %i images",
    (count, gridClass, lastSpans) => {
      renderDetail({ ...pages[0]!, media: basePage.media.slice(0, count) });

      expect(screen.getAllByRole("img")).toHaveLength(count);
      const thumbnails = screen.getByTestId("gallery-thumbnails");
      expect(thumbnails).toHaveClass(gridClass);
      const tiles = screen.getAllByTestId("gallery-thumbnail");
      expect(tiles).toHaveLength(count - 1);
      expect(tiles.at(-1)).toHaveClass(lastSpans ? "col-span-2" : "col-span-1");
    },
  );

  it("localizes labels, weekday 7, duration, price, and no-image state", () => {
    const { cover, ...withoutCover } = pages[0]!;
    expect(cover).toBeDefined();
    renderDetail(
      {
        ...withoutCover,
        media: [],
        openingPeriods: [
          {
            weekday: 7,
            opensAt: "09:00",
            closesAt: "18:00",
            crossesMidnight: false,
          },
        ],
      },
      "zh-CN",
      zhMessages,
    );

    expect(screen.getByText("暂无图片")).toBeVisible();
    expect(screen.getByText(/星期日/)).toBeVisible();
    expect(screen.queryByText(/Sunday/)).not.toBeInTheDocument();
    expect(screen.getByText("90 分钟")).toBeVisible();
    expect(
      screen.getByText(
        new Intl.NumberFormat("zh-CN", {
          style: "currency",
          currency: "CNY",
        }).format(88.5),
      ),
    ).toBeVisible();
    expect(screen.getByRole("link", { name: "返回地点列表" })).toHaveAttribute(
      "href",
      "/zh-CN/pois",
    );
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
    expect(
      screen.queryByText("Children under six enter free."),
    ).not.toBeInTheDocument();
    expect(
      screen.queryByText("Ceramics from the Ming dynasty."),
    ).not.toBeInTheDocument();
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
