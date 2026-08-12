import type { WebLocale } from "../../lib/i18n/locales";

export type PoiCategory =
  | "attraction"
  | "restaurant"
  | "museum"
  | "shopping"
  | "experience"
  | "embassy";

export interface PoiListQuery {
  limit: number;
  cursor?: string;
  cityId?: string;
  category?: PoiCategory;
  cuisineId?: string;
  facilityId?: string;
  latitude?: number;
  longitude?: number;
  radiusMeters?: number;
}

export interface NamedReference {
  id: string;
  code: string;
  name: string;
}

export interface PoiCity {
  id: string;
  name: string;
}

export interface PoiLocation {
  latitude: number;
  longitude: number;
}

export interface PoiMoney {
  amount: string;
  currency: "CNY";
}

export interface PoiMedia {
  mediaAssetId: string;
  purpose: "cover" | "gallery";
  sortOrder: number;
  url: string;
  width?: number;
  height?: number;
  altText: string;
}

export interface PoiOpeningPeriod {
  weekday: number;
  opensAt: string;
  closesAt: string;
  crossesMidnight: boolean;
  validFrom?: string;
  validUntil?: string;
}

export interface PoiListItem {
  id: string;
  category: PoiCategory;
  locale: string;
  name: string;
  summary?: string;
  city: PoiCity;
  address?: string;
  location?: PoiLocation;
  referencePrice?: PoiMoney;
  cover?: PoiMedia;
  sortOrder: number;
  updatedAt: string;
}

export interface PoiListPage {
  items: readonly PoiListItem[];
  nextCursor?: string;
  limit: number;
}

export type PoiCategoryDetails =
  | {
      category: "attraction";
      type: NamedReference;
      recommendedDurationMinutes?: number;
    }
  | {
      category: "restaurant";
      cuisine: NamedReference;
      isHalal?: boolean;
      isVegetarian?: boolean;
      priceRange?: number;
    }
  | { category: "museum"; type: NamedReference; isFree: boolean }
  | {
      category: "shopping";
      shoppingType: NamedReference;
      representativeBrands: readonly string[];
      hasDiningArea?: boolean;
      hasParking?: boolean;
    }
  | {
      category: "experience";
      experienceCategory: NamedReference;
      durationMinutes?: number;
    }
  | {
      category: "embassy";
      countryCode: string;
      missionType: "embassy" | "consulate" | "consulate_general";
      phone?: string;
      emergencyPhone?: string;
      website?: string;
      email?: string;
      consularHours?: string;
      visaService: boolean;
      visaAppointmentUrl?: string;
    };

export interface PoiDetailPage extends PoiListItem {
  description: string;
  seoTitle: string;
  seoDescription: string;
  phone?: string;
  openingPeriods: readonly PoiOpeningPeriod[];
  media: readonly PoiMedia[];
  facilities: readonly NamedReference[];
  bestTimeToVisit?: string;
  tips?: string;
  freePolicy?: string;
  collectionHighlights?: string;
  categoryDetails: PoiCategoryDetails;
}

export type PoiListOutcome =
  | { kind: "ready"; page: PoiListPage }
  | { kind: "invalid-query"; field: string }
  | { kind: "unavailable"; retryable: boolean };

export type PoiDetailOutcome =
  | { kind: "ready"; page: PoiDetailPage }
  | { kind: "not-found" }
  | { kind: "redirect"; canonicalHref: string }
  | { kind: "unavailable"; retryable: boolean };

export interface PoiReader {
  list(query: PoiListQuery, locale: WebLocale): Promise<PoiListOutcome>;
  detail(routeSegment: string, locale: WebLocale): Promise<PoiDetailOutcome>;
}
