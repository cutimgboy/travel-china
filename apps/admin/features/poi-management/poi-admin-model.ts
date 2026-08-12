export type PoiCategoryView =
  | "attraction"
  | "restaurant"
  | "museum"
  | "shopping"
  | "experience"
  | "embassy";

export type PoiStatusView = "draft" | "online" | "offline";

export interface PoiListItem {
  category: PoiCategoryView;
  cityId: string;
  id: string;
  name: string;
  sortOrder: number;
  status: PoiStatusView;
  updatedAt: string;
  version: number;
}

export interface PoiListQuery {
  category?: PoiCategoryView;
  cityId?: string;
  cursor?: string;
  dictionaryId?: string;
  facilityId?: string;
  keyword?: string;
  sort: "sortOrder" | "updatedAt";
  status?: PoiStatusView;
}

export interface PoiListCapabilities {
  dictionaryFilter: boolean;
  facilityFilter: boolean;
  keywordFilter: boolean;
  overview: boolean;
  stableSort: boolean;
}

export interface PoiListOverview {
  all: number;
  draft: number;
  offline: number;
  online: number;
  translationMissing: number;
}

export interface PoiListPage {
  items: readonly PoiListItem[];
  nextCursor?: string;
  overview?: PoiListOverview;
  total: number;
}

export interface PoiEditorOption {
  applicableCategories?: readonly PoiCategoryView[];
  disabled?: boolean;
  label: string;
  value: string;
}

export interface PoiStatusLogEntry {
  actorName: string;
  afterVersion: number;
  at: string;
  beforeVersion: number;
  fromStatus?: PoiStatusView;
  requestId: string;
  toStatus: PoiStatusView;
}
