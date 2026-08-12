import { z } from "zod";

import { poiLocales } from "./poi-editor-draft";

const inputString = z.string();
const emptyOrMoney = inputString.refine(
  (value) => value === "" || /^\d+(?:\.\d{1,4})?$/.test(value),
  "请输入有效金额",
);
const emptyOrNonNegativeInteger = inputString.refine(
  (value) => value === "" || /^\d+$/.test(value),
  "请输入非负整数",
);
const emptyOrPhone = inputString.refine(
  (value) => value === "" || /^\+?[0-9()\-\s]{5,24}$/.test(value),
  "请输入有效电话号码",
);
const coordinate = (minimum: number, maximum: number) =>
  inputString.refine((value) => {
    if (value === "") return true;
    if (!/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/.test(value)) return false;
    const number = Number(value);
    return number >= minimum && number <= maximum;
  }, "请输入有效坐标");

const translationSchema = z.object({
  address: inputString,
  bestTimeToVisit: inputString,
  collectionHighlights: inputString,
  description: inputString,
  freePolicy: inputString,
  name: inputString,
  openingNotes: inputString,
  seoDescription: inputString,
  seoTitle: inputString,
  summary: inputString,
  tips: inputString,
});

const altTextSchema = z.record(z.enum(poiLocales), inputString);

const categoryDetailsSchema = z.discriminatedUnion("category", [
  z.object({
    category: z.literal("attraction"),
    recommendedDurationMinutes: emptyOrNonNegativeInteger,
    typeId: inputString,
  }),
  z.object({
    category: z.literal("restaurant"),
    cuisineId: inputString,
    isHalal: z.boolean(),
    isVegetarian: z.boolean(),
    priceRange: inputString.refine(
      (value) => value === "" || /^[1-5]$/.test(value),
      "价格等级应为 1 至 5",
    ),
  }),
  z.object({ category: z.literal("museum"), typeId: inputString }),
  z.object({
    category: z.literal("shopping"),
    hasDiningArea: z.boolean(),
    hasParking: z.boolean(),
    representativeBrands: z.array(inputString).readonly(),
    shoppingTypeId: inputString,
  }),
  z.object({
    category: z.literal("experience"),
    categoryId: inputString,
    durationMinutes: emptyOrNonNegativeInteger,
  }),
  z.object({
    category: z.literal("embassy"),
    consularHours: inputString,
    countryCode: inputString,
    email: inputString.refine(
      (value) => value === "" || z.email().safeParse(value).success,
      "请输入有效邮箱",
    ),
    emergencyPhone: emptyOrPhone,
    missionType: inputString,
    phone: emptyOrPhone,
    visaAppointmentUrl: inputString.refine(
      (value) => value === "" || z.url().safeParse(value).success,
      "请输入有效网址",
    ),
    visaService: z.boolean(),
    website: inputString.refine(
      (value) => value === "" || z.url().safeParse(value).success,
      "请输入有效网址",
    ),
  }),
]);

export const poiEditorDraftSchema = z.object({
  categoryDetails: categoryDetailsSchema,
  cityId: inputString,
  facilityIds: z.array(inputString).readonly(),
  location: z.object({
    latitude: coordinate(-90, 90),
    longitude: coordinate(-180, 180),
  }),
  media: z
    .array(
      z.object({
        altTextByLocale: altTextSchema,
        mediaAssetId: inputString,
        purpose: z.enum(["cover", "gallery"]),
        sortOrder: z.number().int().nonnegative(),
      }),
    )
    .readonly(),
  openingPeriods: z
    .array(
      z.object({
        closesAt: inputString,
        crossesMidnight: z.boolean(),
        opensAt: inputString,
        validFrom: inputString,
        validUntil: inputString,
        weekday: z.number().int().min(1).max(7),
      }),
    )
    .readonly(),
  phone: emptyOrPhone,
  referencePrice: emptyOrMoney,
  sortOrder: emptyOrNonNegativeInteger,
  translations: z.record(z.enum(poiLocales), translationSchema),
});
