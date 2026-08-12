import type { PoiCategoryView } from "./poi-admin-model";

export const poiLocales = [
  "en",
  "zh",
  "zh-TW",
  "ja",
  "ko",
  "vi",
  "th",
  "ms",
  "fr",
  "it",
  "id",
  "ru",
  "pt",
] as const;

export type PoiLocale = (typeof poiLocales)[number];

export const poiLocaleLabels: Record<PoiLocale, string> = {
  en: "English",
  zh: "简体中文",
  "zh-TW": "繁體中文",
  ja: "日本語",
  ko: "한국어",
  vi: "Tiếng Việt",
  th: "ไทย",
  ms: "Bahasa Melayu",
  fr: "Français",
  it: "Italiano",
  id: "Bahasa Indonesia",
  ru: "Русский",
  pt: "Português",
};

export interface PoiTranslationDraft {
  address: string;
  bestTimeToVisit: string;
  collectionHighlights: string;
  description: string;
  freePolicy: string;
  name: string;
  openingNotes: string;
  seoDescription: string;
  seoTitle: string;
  summary: string;
  tips: string;
}

export interface PoiMediaDraft {
  altTextByLocale: Record<PoiLocale, string>;
  mediaAssetId: string;
  purpose: "cover" | "gallery";
  sortOrder: number;
}

export interface PoiOpeningPeriodDraft {
  closesAt: string;
  crossesMidnight: boolean;
  opensAt: string;
  validFrom: string;
  validUntil: string;
  weekday: number;
}

export type PoiCategoryDetailsDraft =
  | {
      category: "attraction";
      recommendedDurationMinutes: string;
      typeId: string;
    }
  | {
      category: "restaurant";
      cuisineId: string;
      isHalal: boolean;
      isVegetarian: boolean;
      priceRange: string;
    }
  | { category: "museum"; typeId: string }
  | {
      category: "shopping";
      hasDiningArea: boolean;
      hasParking: boolean;
      representativeBrands: readonly string[];
      shoppingTypeId: string;
    }
  | { category: "experience"; categoryId: string; durationMinutes: string }
  | {
      category: "embassy";
      consularHours: string;
      countryCode: string;
      email: string;
      emergencyPhone: string;
      missionType: string;
      phone: string;
      visaAppointmentUrl: string;
      visaService: boolean;
      website: string;
    };

export interface PoiEditorDraft {
  categoryDetails: PoiCategoryDetailsDraft;
  cityId: string;
  facilityIds: readonly string[];
  location: { latitude: string; longitude: string };
  media: readonly PoiMediaDraft[];
  openingPeriods: readonly PoiOpeningPeriodDraft[];
  phone: string;
  referencePrice: string;
  sortOrder: string;
  translations: Record<PoiLocale, PoiTranslationDraft>;
}

export type PoiEditorDraftSource = Omit<
  Partial<PoiEditorDraft>,
  "categoryDetails" | "translations"
> & {
  categoryDetails: PoiCategoryDetailsDraft;
  translations?: Partial<Record<PoiLocale, Partial<PoiTranslationDraft>>>;
};

const requiredTranslationFields = [
  "name",
  "summary",
  "description",
  "address",
  "seoTitle",
  "seoDescription",
] as const satisfies readonly (keyof PoiTranslationDraft)[];

function emptyTranslation(): PoiTranslationDraft {
  return {
    address: "",
    bestTimeToVisit: "",
    collectionHighlights: "",
    description: "",
    freePolicy: "",
    name: "",
    openingNotes: "",
    seoDescription: "",
    seoTitle: "",
    summary: "",
    tips: "",
  };
}

function emptyTranslations(): Record<PoiLocale, PoiTranslationDraft> {
  return Object.fromEntries(
    poiLocales.map((locale) => [locale, emptyTranslation()]),
  ) as Record<PoiLocale, PoiTranslationDraft>;
}

function emptyAltText(): Record<PoiLocale, string> {
  return Object.fromEntries(poiLocales.map((locale) => [locale, ""])) as Record<
    PoiLocale,
    string
  >;
}

export function createCategoryDetailsDraft(
  category: PoiCategoryView,
): PoiCategoryDetailsDraft {
  switch (category) {
    case "attraction":
      return {
        category,
        recommendedDurationMinutes: "",
        typeId: "",
      };
    case "restaurant":
      return {
        category,
        cuisineId: "",
        isHalal: false,
        isVegetarian: false,
        priceRange: "",
      };
    case "museum":
      return { category, typeId: "" };
    case "shopping":
      return {
        category,
        hasDiningArea: false,
        hasParking: false,
        representativeBrands: [],
        shoppingTypeId: "",
      };
    case "experience":
      return { category, categoryId: "", durationMinutes: "" };
    case "embassy":
      return {
        category,
        consularHours: "",
        countryCode: "",
        email: "",
        emergencyPhone: "",
        missionType: "",
        phone: "",
        visaAppointmentUrl: "",
        visaService: false,
        website: "",
      };
  }
}

export function createEmptyPoiEditorDraft(
  category: PoiCategoryView,
): PoiEditorDraft {
  return {
    categoryDetails: createCategoryDetailsDraft(category),
    cityId: "",
    facilityIds: [],
    location: { latitude: "", longitude: "" },
    media: [],
    openingPeriods: [],
    phone: "",
    referencePrice: "",
    sortOrder: "",
    translations: emptyTranslations(),
  };
}

export function toPoiEditorDraft(source: PoiEditorDraftSource): PoiEditorDraft {
  const translations = emptyTranslations();
  for (const locale of poiLocales) {
    Object.assign(translations[locale], source.translations?.[locale]);
  }

  return {
    categoryDetails: structuredClone(source.categoryDetails),
    cityId: source.cityId ?? "",
    facilityIds: [...(source.facilityIds ?? [])],
    location: {
      latitude: source.location?.latitude ?? "",
      longitude: source.location?.longitude ?? "",
    },
    media: (source.media ?? []).map((item) => ({
      ...item,
      altTextByLocale: { ...emptyAltText(), ...item.altTextByLocale },
    })),
    openingPeriods: (source.openingPeriods ?? []).map((period) => ({
      ...period,
    })),
    phone: source.phone ?? "",
    referencePrice: source.referencePrice ?? "",
    sortOrder: source.sortOrder ?? "",
    translations,
  };
}

export function toTranslationProgress(draft: PoiEditorDraft): {
  complete: number;
  total: number;
} {
  return {
    complete: poiLocales.filter((locale) =>
      requiredTranslationFields.every(
        (field) => draft.translations[locale][field].trim().length > 0,
      ),
    ).length,
    total: poiLocales.length,
  };
}
