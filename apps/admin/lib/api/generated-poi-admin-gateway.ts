import {
  createPoi,
  deletePoi,
  getAdminPoi,
  getAdminSession,
  listAdminPois,
  listPoiDictionaries,
  listPoiEditorReferences,
  listPoiStatusLog,
  offlinePoi,
  publishPoi,
  replacePoiFacilities,
  replacePoiMedia,
  replacePoiTranslations,
  updatePoi,
} from "@travel-china/api-client/admin";
import type {
  CreatePoiRequest,
  Locale,
  PoiCategory,
  PoiCategoryDetails,
  PoiDetail,
  PoiMedia,
  PoiOpeningPeriod,
  PoiStatus,
  PoiTranslation,
  UpdatePoiRequest,
} from "@travel-china/api-client/admin-model";
import { browserRequestOptions } from "@travel-china/api-client/browser-client";
import { ApiError } from "@travel-china/api-client/errors";

import type {
  PoiAdminFailure,
  PoiAdminGateway,
  PoiEditorOptions,
  PoiEditorRecord,
  SavePoiDraftCommand,
  VersionedPoiAction,
} from "../../features/poi-management/poi-admin-gateway";
import type {
  PoiEditorOption,
  PoiListPage,
  PoiListQuery,
  PoiStatusLogEntry,
} from "../../features/poi-management/poi-admin-model";
import {
  poiLocales,
  toPoiEditorDraft,
  type PoiCategoryDetailsDraft,
  type PoiEditorDraft,
  type PoiLocale,
  type PoiTranslationDraft,
} from "../../features/poi-management/poi-editor-draft";

const generatedCategories = [
  "attraction",
  "restaurant",
  "museum",
  "shopping",
  "experience",
  "embassy",
] as const satisfies readonly PoiCategory[];
const generatedLocales = poiLocales satisfies readonly Locale[];
const generatedStatuses = [
  "draft",
  "online",
  "offline",
] as const satisfies readonly PoiStatus[];

const allGeneratedCategories = {
  attraction: true,
  embassy: true,
  experience: true,
  museum: true,
  restaurant: true,
  shopping: true,
} satisfies Record<PoiCategory, true>;
const allGeneratedLocales = {
  en: true,
  fr: true,
  id: true,
  it: true,
  ja: true,
  ko: true,
  ms: true,
  pt: true,
  ru: true,
  th: true,
  vi: true,
  zh: true,
  "zh-TW": true,
} satisfies Record<Locale, true>;
const allGeneratedStatuses = {
  draft: true,
  offline: true,
  online: true,
} satisfies Record<PoiStatus, true>;
void generatedCategories;
void generatedLocales;
void generatedStatuses;
void allGeneratedCategories;
void allGeneratedLocales;
void allGeneratedStatuses;

export interface GeneratedPoiAdminGatewayOptions {
  fetch?: typeof globalThis.fetch;
  requestIdFactory?: () => string;
}

export class GeneratedPoiAdminGateway implements PoiAdminGateway {
  readonly listCapabilities = {
    dictionaryFilter: true,
    facilityFilter: true,
    keywordFilter: true,
    overview: true,
    stableSort: true,
  } as const;

  private readonly fetch: typeof globalThis.fetch | undefined;
  private readonly requestIdFactory: () => string;
  private csrfToken: string | undefined;

  constructor(options: GeneratedPoiAdminGatewayOptions = {}) {
    this.fetch = options.fetch;
    this.requestIdFactory = options.requestIdFactory ?? defaultRequestId;
  }

  async list(query: PoiListQuery): Promise<PoiListPage> {
    return this.guard(async () => {
      const response = await listAdminPois(
        {
          ...(query.cursor === undefined ? {} : { cursor: query.cursor }),
          ...(query.cityId === undefined ? {} : { cityId: query.cityId }),
          ...(query.category === undefined ? {} : { category: query.category }),
          ...(query.status === undefined ? {} : { status: query.status }),
          ...(query.keyword === undefined ? {} : { keyword: query.keyword }),
          ...(query.dictionaryId === undefined
            ? {}
            : { dictionaryId: query.dictionaryId }),
          ...(query.facilityId === undefined
            ? {}
            : { facilityId: query.facilityId }),
          sort: query.sort,
        },
        this.requestOptions(),
      );
      if (response.status !== 200) throw new Error("unexpected list response");
      return {
        items: response.data.items.map((item) => ({
          category: item.category,
          cityId: item.cityId,
          id: item.id,
          name: item.translation.name,
          sortOrder: item.sortOrder,
          status: item.status,
          updatedAt: item.updatedAt,
          version: item.version,
        })),
        ...(response.data.nextCursor === undefined
          ? {}
          : { nextCursor: response.data.nextCursor }),
        overview: response.data.overview,
        total: response.data.total,
      };
    });
  }

  async loadEditor(poiId: string): Promise<PoiEditorRecord> {
    return this.guard(async () => {
      const response = await getAdminPoi(poiId, this.requestOptions());
      if (response.status !== 200)
        throw new Error("unexpected detail response");
      return recordFromDetail(response.data);
    });
  }

  async loadEditorOptions(): Promise<PoiEditorOptions> {
    return this.guard(async () => {
      const items: Array<{
        active: boolean;
        code: string;
        id: string;
        kind:
          | "type"
          | "cuisine"
          | "shopping_type"
          | "experience_category"
          | "facility";
        name: string;
        applicableCategories: PoiCategory[];
      }> = [];
      let cursor: string | undefined;
      do {
        const response = await listPoiDictionaries(
          {
            locale: "zh",
            limit: 100,
            ...(cursor === undefined ? {} : { cursor }),
          },
          this.requestOptions(),
        );
        if (response.status !== 200) {
          throw new Error("unexpected dictionary response");
        }
        items.push(...response.data.items);
        cursor = response.data.nextCursor;
      } while (cursor !== undefined);

      const references: Array<{
        id: string;
        kind: "city" | "media_asset";
        name: string;
      }> = [];
      let referenceCursor: string | undefined;
      do {
        const response = await listPoiEditorReferences(
          {
            locale: "zh",
            limit: 100,
            ...(referenceCursor === undefined
              ? {}
              : { cursor: referenceCursor }),
          },
          this.requestOptions(),
        );
        if (response.status !== 200) {
          throw new Error("unexpected editor-reference response");
        }
        references.push(...response.data.items);
        referenceCursor = response.data.nextCursor;
      } while (referenceCursor !== undefined);

      const option = (item: (typeof items)[number]): PoiEditorOption => ({
        applicableCategories: item.applicableCategories,
        disabled: !item.active,
        label: item.name,
        value: item.id,
      });
      return {
        cities: references
          .filter((item) => item.kind === "city")
          .map((item) => ({ label: item.name, value: item.id })),
        experienceCategories: items
          .filter((item) => item.kind === "experience_category")
          .map(option),
        facilities: items
          .filter((item) => item.kind === "facility")
          .map(option),
        museumTypes: items
          .filter(
            (item) =>
              item.kind === "type" &&
              item.applicableCategories.includes("museum"),
          )
          .map(option),
        mediaAssets: references
          .filter((item) => item.kind === "media_asset")
          .map((item) => ({ label: item.name, value: item.id })),
        poiTypes: items
          .filter(
            (item) =>
              item.kind === "type" &&
              item.applicableCategories.includes("attraction"),
          )
          .map(option),
        restaurantCuisines: items
          .filter((item) => item.kind === "cuisine")
          .map(option),
        shoppingTypes: items
          .filter((item) => item.kind === "shopping_type")
          .map(option),
      };
    });
  }

  async loadStatusLog(poiId: string): Promise<readonly PoiStatusLogEntry[]> {
    return this.guard(async () => {
      const entries: PoiStatusLogEntry[] = [];
      let cursor: string | undefined;
      do {
        const response = await listPoiStatusLog(
          poiId,
          { limit: 100, ...(cursor === undefined ? {} : { cursor }) },
          this.requestOptions(),
        );
        if (response.status !== 200) {
          throw new Error("unexpected status-log response");
        }
        entries.push(
          ...response.data.items.map((entry) => ({
            actorName: entry.actorName,
            afterVersion: entry.afterVersion,
            at: entry.occurredAt,
            beforeVersion: entry.beforeVersion,
            ...(entry.beforeStatus === undefined
              ? {}
              : { fromStatus: entry.beforeStatus }),
            requestId: entry.requestId,
            toStatus: entry.afterStatus,
          })),
        );
        cursor = response.data.nextCursor;
      } while (cursor !== undefined);
      return entries;
    });
  }

  async createDraft(
    draft: PoiEditorDraft,
    idempotencyKey: string,
  ): Promise<PoiEditorRecord> {
    return this.guard(async () => {
      const response = await createPoi(
        createRequestFromDraft(draft),
        await this.unsafeHeaders(idempotencyKey),
        this.requestOptions(),
      );
      if (response.status !== 201)
        throw new Error("unexpected create response");
      return recordFromDetail(response.data);
    });
  }

  async saveDraft(command: SavePoiDraftCommand): Promise<PoiEditorRecord> {
    return this.guard(async () => {
      const headers = await this.unsafeHeaders(command.idempotencyKey);
      let response = await updatePoi(
        command.poiId,
        updateRequestFromDraft(command.draft, command.version),
        headers,
        this.requestOptions(),
      );
      if (response.status !== 200)
        throw new Error("unexpected update response");
      response = await replacePoiTranslations(
        command.poiId,
        {
          version: response.data.version,
          translations: translationsFromDraft(command.draft),
        },
        headers,
        this.requestOptions(),
      );
      if (response.status !== 200) {
        throw new Error("unexpected translations response");
      }
      response = await replacePoiMedia(
        command.poiId,
        {
          version: response.data.version,
          media: mediaFromDraft(command.draft),
        },
        headers,
        this.requestOptions(),
      );
      if (response.status !== 200) throw new Error("unexpected media response");
      response = await replacePoiFacilities(
        command.poiId,
        {
          version: response.data.version,
          facilityIds: [...command.draft.facilityIds],
        },
        headers,
        this.requestOptions(),
      );
      if (response.status !== 200) {
        throw new Error("unexpected facilities response");
      }
      return recordFromDetail(response.data);
    });
  }

  async publish(command: VersionedPoiAction): Promise<PoiEditorRecord> {
    return this.guard(async () => {
      const response = await publishPoi(
        command.poiId,
        { version: command.version },
        await this.unsafeHeaders(command.idempotencyKey),
        this.requestOptions(),
      );
      if (response.status !== 200)
        throw new Error("unexpected publish response");
      return recordFromDetail(response.data);
    });
  }

  async offline(command: VersionedPoiAction): Promise<PoiEditorRecord> {
    return this.guard(async () => {
      const response = await offlinePoi(
        command.poiId,
        { version: command.version },
        await this.unsafeHeaders(command.idempotencyKey),
        this.requestOptions(),
      );
      if (response.status !== 200)
        throw new Error("unexpected offline response");
      return recordFromDetail(response.data);
    });
  }

  async softDelete(command: VersionedPoiAction): Promise<void> {
    return this.guard(async () => {
      await deletePoi(
        command.poiId,
        { version: command.version },
        await this.unsafeHeaders(command.idempotencyKey),
        this.requestOptions(),
      );
    });
  }

  private requestOptions() {
    return browserRequestOptions(
      {
        baseURL: "",
        ...(this.fetch === undefined ? {} : { fetch: this.fetch }),
        requestId: this.requestIdFactory(),
      },
      { cache: "no-store" },
    );
  }

  private async unsafeHeaders(idempotencyKey: string) {
    if (this.csrfToken === undefined) {
      const response = await getAdminSession(this.requestOptions());
      if (response.status !== 200) {
        throw new Error("unexpected session response");
      }
      this.csrfToken = response.data.csrfToken;
    }
    return {
      "Idempotency-Key": idempotencyKey,
      "X-CSRF-Token": this.csrfToken,
    };
  }

  private async guard<T>(operation: () => Promise<T>): Promise<T> {
    try {
      return await operation();
    } catch (error) {
      throw failureFromError(error);
    }
  }
}

function defaultRequestId(): string {
  return globalThis.crypto?.randomUUID?.() ?? `admin-poi-${Date.now()}`;
}

function failureFromError(error: unknown): PoiAdminFailure {
  if (!(error instanceof ApiError)) {
    return { kind: "service", requestId: "unknown", retryable: false };
  }
  const { payload, status } = error;
  switch (status) {
    case 401:
      return { kind: "unauthorized", requestId: payload.requestId };
    case 403:
      return { kind: "forbidden", requestId: payload.requestId };
    case 404:
      return { kind: "notFound", requestId: payload.requestId };
    case 409:
      return { kind: "conflict", requestId: payload.requestId };
    case 400:
    case 422:
      return {
        fieldErrors: payload.fieldErrors,
        kind: "validation",
        requestId: payload.requestId,
      };
    default:
      return {
        kind: "service",
        requestId: payload.requestId,
        retryable: payload.retryable,
      };
  }
}

function recordFromDetail(detail: PoiDetail): PoiEditorRecord {
  const translations = Object.fromEntries(
    detail.translations.map((translation) => [
      translation.locale,
      {
        address: translation.address ?? "",
        bestTimeToVisit: translation.bestTimeToVisit ?? "",
        collectionHighlights: translation.collectionHighlights ?? "",
        description: translation.description ?? "",
        freePolicy: translation.freePolicy ?? "",
        name: translation.name,
        openingNotes: translation.openingNotes ?? "",
        seoDescription: translation.seoDescription ?? "",
        seoTitle: translation.seoTitle ?? "",
        summary: translation.summary ?? "",
        tips: translation.tips ?? "",
      },
    ]),
  );
  return {
    draft: toPoiEditorDraft({
      categoryDetails: categoryDetailsFromDTO(detail.categoryDetails),
      cityId: detail.cityId,
      facilityIds: detail.facilityIds,
      ...(detail.location === undefined
        ? {}
        : {
            location: {
              latitude: String(detail.location.latitude),
              longitude: String(detail.location.longitude),
            },
          }),
      media: detail.media.map((media) => ({
        altTextByLocale: Object.fromEntries(
          media.translations.map((translation) => [
            translation.locale,
            translation.altText,
          ]),
        ) as Record<PoiLocale, string>,
        mediaAssetId: media.mediaAssetId,
        purpose: media.purpose,
        sortOrder: media.sortOrder,
      })),
      openingPeriods: detail.openingPeriods.map((period) => ({
        closesAt: period.closesAt,
        crossesMidnight: period.crossesMidnight,
        opensAt: period.opensAt,
        validFrom: period.validFrom ?? "",
        validUntil: period.validUntil ?? "",
        weekday: period.weekday,
      })),
      phone: detail.phone ?? "",
      referencePrice: detail.referencePrice?.amount ?? "",
      sortOrder: String(detail.sortOrder),
      translations,
    }),
    id: detail.id,
    status: detail.status,
    version: detail.version,
  };
}

function categoryDetailsFromDTO(
  value: PoiCategoryDetails,
): PoiCategoryDetailsDraft {
  switch (value.category) {
    case "attraction":
      return {
        category: value.category,
        recommendedDurationMinutes:
          value.recommendedDurationMinutes === undefined
            ? ""
            : String(value.recommendedDurationMinutes),
        typeId: value.typeId ?? "",
      };
    case "restaurant":
      return {
        category: value.category,
        cuisineId: value.cuisineId ?? "",
        isHalal: value.isHalal ?? false,
        isVegetarian: value.isVegetarian ?? false,
        priceRange:
          value.priceRange === undefined ? "" : String(value.priceRange),
      };
    case "museum":
      return { category: value.category, typeId: value.typeId ?? "" };
    case "shopping":
      return {
        category: value.category,
        hasDiningArea: value.hasDiningArea ?? false,
        hasParking: value.hasParking ?? false,
        representativeBrands: value.representativeBrands ?? [],
        shoppingTypeId: value.shoppingTypeId ?? "",
      };
    case "experience":
      return {
        category: value.category,
        categoryId: value.categoryId ?? "",
        durationMinutes:
          value.durationMinutes === undefined
            ? ""
            : String(value.durationMinutes),
      };
    case "embassy":
      return {
        category: value.category,
        consularHours: value.consularHours ?? "",
        countryCode: value.countryCode ?? "",
        email: value.email ?? "",
        emergencyPhone: value.emergencyPhone ?? "",
        missionType: value.missionType ?? "",
        phone: value.phone ?? "",
        visaAppointmentUrl: value.visaAppointmentUrl ?? "",
        visaService: value.visaService ?? false,
        website: value.website ?? "",
      };
  }
}

function createRequestFromDraft(draft: PoiEditorDraft): CreatePoiRequest {
  return {
    ...baseRequestFromDraft(draft),
    category: draft.categoryDetails.category,
    ...(draft.phone.trim() === "" ? {} : { phone: draft.phone }),
    facilityIds: [...draft.facilityIds],
    media: mediaFromDraft(draft),
    translations: translationsFromDraft(draft),
  };
}

function updateRequestFromDraft(
  draft: PoiEditorDraft,
  version: number,
): UpdatePoiRequest {
  return {
    ...baseRequestFromDraft(draft),
    phone: draft.phone.trim() === "" ? null : draft.phone,
    version,
  };
}

function baseRequestFromDraft(draft: PoiEditorDraft) {
  const sortOrder = optionalNumber(draft.sortOrder);
  const latitude = optionalNumber(draft.location.latitude);
  const longitude = optionalNumber(draft.location.longitude);
  return {
    categoryDetails: categoryDetailsToDTO(draft.categoryDetails),
    cityId: draft.cityId,
    ...(latitude === undefined || longitude === undefined
      ? {}
      : { location: { latitude, longitude } }),
    openingPeriods: draft.openingPeriods.map((period): PoiOpeningPeriod => ({
      closesAt: period.closesAt,
      crossesMidnight: period.crossesMidnight,
      opensAt: period.opensAt,
      ...(period.validFrom.trim() === ""
        ? {}
        : { validFrom: period.validFrom }),
      ...(period.validUntil.trim() === ""
        ? {}
        : { validUntil: period.validUntil }),
      weekday: period.weekday,
    })),
    ...(draft.referencePrice.trim() === ""
      ? {}
      : {
          referencePrice: {
            amount: draft.referencePrice,
            currency: "CNY" as const,
          },
        }),
    ...(sortOrder === undefined ? {} : { sortOrder }),
  };
}

function categoryDetailsToDTO(
  value: PoiCategoryDetailsDraft,
): PoiCategoryDetails {
  switch (value.category) {
    case "attraction":
      const recommendedDurationMinutes = optionalNumber(
        value.recommendedDurationMinutes,
      );
      return {
        category: value.category,
        ...(recommendedDurationMinutes === undefined
          ? {}
          : { recommendedDurationMinutes }),
        ...(value.typeId === "" ? {} : { typeId: value.typeId }),
      };
    case "restaurant":
      return {
        category: value.category,
        ...(value.cuisineId === "" ? {} : { cuisineId: value.cuisineId }),
        isHalal: value.isHalal,
        isVegetarian: value.isVegetarian,
        ...(optionalNumber(value.priceRange) === undefined
          ? {}
          : {
              priceRange: optionalNumber(value.priceRange) as 1 | 2 | 3 | 4 | 5,
            }),
      };
    case "museum":
      return {
        category: value.category,
        ...(value.typeId === "" ? {} : { typeId: value.typeId }),
      };
    case "shopping":
      return {
        category: value.category,
        hasDiningArea: value.hasDiningArea,
        hasParking: value.hasParking,
        representativeBrands: [...value.representativeBrands],
        ...(value.shoppingTypeId === ""
          ? {}
          : { shoppingTypeId: value.shoppingTypeId }),
      };
    case "experience":
      const durationMinutes = optionalNumber(value.durationMinutes);
      return {
        category: value.category,
        ...(value.categoryId === "" ? {} : { categoryId: value.categoryId }),
        ...(durationMinutes === undefined ? {} : { durationMinutes }),
      };
    case "embassy":
      return {
        category: value.category,
        ...(value.consularHours === ""
          ? {}
          : { consularHours: value.consularHours }),
        ...(value.countryCode === "" ? {} : { countryCode: value.countryCode }),
        ...(value.email === "" ? {} : { email: value.email }),
        ...(value.emergencyPhone === ""
          ? {}
          : { emergencyPhone: value.emergencyPhone }),
        ...(value.missionType === ""
          ? {}
          : {
              missionType: value.missionType as
                "embassy" | "consulate" | "consulate_general",
            }),
        ...(value.phone === "" ? {} : { phone: value.phone }),
        ...(value.visaAppointmentUrl === ""
          ? {}
          : { visaAppointmentUrl: value.visaAppointmentUrl }),
        visaService: value.visaService,
        ...(value.website === "" ? {} : { website: value.website }),
      };
  }
}

function translationsFromDraft(draft: PoiEditorDraft): PoiTranslation[] {
  return poiLocales.flatMap((locale) => {
    const value = draft.translations[locale];
    if (value.name.trim() === "") return [];
    return [
      {
        locale,
        name: value.name,
        ...optionalTextFields(value),
      },
    ];
  });
}

function optionalTextFields(
  value: PoiTranslationDraft,
): Omit<Partial<PoiTranslation>, "locale" | "name"> {
  return {
    ...(value.address.trim() === "" ? {} : { address: value.address }),
    ...(value.bestTimeToVisit.trim() === ""
      ? {}
      : { bestTimeToVisit: value.bestTimeToVisit }),
    ...(value.collectionHighlights.trim() === ""
      ? {}
      : { collectionHighlights: value.collectionHighlights }),
    ...(value.description.trim() === ""
      ? {}
      : { description: value.description }),
    ...(value.freePolicy.trim() === "" ? {} : { freePolicy: value.freePolicy }),
    ...(value.openingNotes.trim() === ""
      ? {}
      : { openingNotes: value.openingNotes }),
    ...(value.seoDescription.trim() === ""
      ? {}
      : { seoDescription: value.seoDescription }),
    ...(value.seoTitle.trim() === "" ? {} : { seoTitle: value.seoTitle }),
    ...(value.summary.trim() === "" ? {} : { summary: value.summary }),
    ...(value.tips.trim() === "" ? {} : { tips: value.tips }),
  };
}

function mediaFromDraft(draft: PoiEditorDraft): PoiMedia[] {
  return draft.media.map((media) => ({
    mediaAssetId: media.mediaAssetId,
    purpose: media.purpose,
    sortOrder: media.sortOrder,
    translations: poiLocales.flatMap((locale) => {
      const altText = media.altTextByLocale[locale];
      return altText.trim() === "" ? [] : [{ altText, locale }];
    }),
  }));
}

function optionalNumber(value: string): number | undefined {
  const normalized = value.trim();
  if (normalized === "") return undefined;
  const parsed = Number(normalized);
  return Number.isFinite(parsed) ? parsed : undefined;
}
