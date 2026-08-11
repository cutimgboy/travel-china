import type {
  PoiCategoryView,
  PoiListQuery,
  PoiStatusView,
} from "./poi-admin-model";

type SearchParam = string | string[] | undefined;

export type PoiListSearchParams = Readonly<Record<string, SearchParam>>;
export type PoiListPatch = {
  [Key in keyof PoiListQuery]?: PoiListQuery[Key] | undefined;
};

const categories = new Set<PoiCategoryView>([
  "attraction",
  "restaurant",
  "museum",
  "shopping",
  "experience",
  "embassy",
]);
const statuses = new Set<PoiStatusView>(["draft", "online", "offline"]);

function singleValue(value: SearchParam): string | undefined {
  const candidate = Array.isArray(value) ? value[0] : value;
  const normalized = candidate?.trim();
  return normalized === "" ? undefined : normalized;
}

function categoryValue(value: SearchParam): PoiCategoryView | undefined {
  const candidate = singleValue(value);
  return candidate !== undefined && categories.has(candidate as PoiCategoryView)
    ? (candidate as PoiCategoryView)
    : undefined;
}

function statusValue(value: SearchParam): PoiStatusView | undefined {
  const candidate = singleValue(value);
  return candidate !== undefined && statuses.has(candidate as PoiStatusView)
    ? (candidate as PoiStatusView)
    : undefined;
}

export function parsePoiListQuery(
  searchParams: PoiListSearchParams,
): PoiListQuery {
  const category = categoryValue(searchParams.category);
  const cityId = singleValue(searchParams.cityId);
  const cursor = singleValue(searchParams.cursor);
  const dictionaryId = singleValue(searchParams.dictionaryId);
  const facilityId = singleValue(searchParams.facilityId);
  const keyword = singleValue(searchParams.keyword);
  const sort =
    singleValue(searchParams.sort) === "updatedAt" ? "updatedAt" : "sortOrder";
  const status = statusValue(searchParams.status);

  return {
    ...(category === undefined ? {} : { category }),
    ...(cityId === undefined ? {} : { cityId }),
    ...(cursor === undefined ? {} : { cursor }),
    ...(dictionaryId === undefined ? {} : { dictionaryId }),
    ...(facilityId === undefined ? {} : { facilityId }),
    ...(keyword === undefined ? {} : { keyword }),
    sort,
    ...(status === undefined ? {} : { status }),
  };
}

export function serializePoiListQuery(query: PoiListQuery): URLSearchParams {
  const params = new URLSearchParams();
  const fields: readonly (keyof PoiListQuery)[] = [
    "keyword",
    "category",
    "cityId",
    "status",
    "dictionaryId",
    "facilityId",
    "sort",
    "cursor",
  ];

  for (const field of fields) {
    const value = query[field];
    if (value !== undefined) params.set(field, value);
  }

  return params;
}

export function withPoiListPatch(
  query: PoiListQuery,
  patch: PoiListPatch,
): PoiListQuery {
  const resetCursor = Object.keys(patch).some((key) => key !== "cursor");
  const next = { ...query, ...patch };

  if (resetCursor) delete next.cursor;

  return parsePoiListQuery(next);
}
