import type { PoiAdminGateway } from "../../features/poi-management/poi-admin-gateway";
import type { PoiListPage } from "../../features/poi-management/poi-admin-model";
import { createEmptyPoiEditorDraft } from "../../features/poi-management/poi-editor-draft";

export const fixturePoiListOverview = {
  all: 42,
  draft: 9,
  offline: 4,
  online: 25,
  translationMissing: 4,
} as const;

export const fixturePoiListPage: PoiListPage = {
  items: [
    {
      category: "restaurant",
      cityId: "beijing",
      id: "poi-haixian",
      name: "海鲜四季",
      sortOrder: 10,
      status: "online",
      updatedAt: "2026-08-11T07:00:00Z",
      version: 3,
    },
    {
      category: "museum",
      cityId: "shanghai",
      id: "poi-museum",
      name: "海派博物馆",
      sortOrder: 20,
      status: "draft",
      updatedAt: "2026-08-10T07:00:00Z",
      version: 2,
    },
  ],
  nextCursor: "cursor-next",
  overview: fixturePoiListOverview,
  total: 42,
};

export const fixturePoiListPageWithoutOverview: PoiListPage = {
  items: fixturePoiListPage.items,
  ...(fixturePoiListPage.nextCursor === undefined
    ? {}
    : { nextCursor: fixturePoiListPage.nextCursor }),
  total: fixturePoiListPage.total,
};

export const poiAdminGatewayFixture: PoiAdminGateway = {
  listCapabilities: {
    dictionaryFilter: true,
    facilityFilter: true,
    keywordFilter: true,
    overview: true,
    stableSort: true,
  },
  async createDraft(draft) {
    return { draft, id: "created-poi", status: "draft", version: 1 };
  },
  async list() {
    return fixturePoiListPage;
  },
  async loadEditor(poiId) {
    return {
      draft: createEmptyPoiEditorDraft("attraction"),
      id: poiId,
      status: "draft",
      version: 1,
    };
  },
  async loadEditorOptions() {
    return {
      cities: [],
      facilities: [],
    };
  },
  async loadStatusLog() {
    return [];
  },
  async offline(command) {
    return {
      draft: createEmptyPoiEditorDraft("attraction"),
      id: command.poiId,
      status: "offline",
      version: command.version + 1,
    };
  },
  async publish(command) {
    return {
      draft: createEmptyPoiEditorDraft("attraction"),
      id: command.poiId,
      status: "online",
      version: command.version + 1,
    };
  },
  async saveDraft(command) {
    return {
      draft: command.draft,
      id: command.poiId,
      status: "draft",
      version: command.version + 1,
    };
  },
  async softDelete() {
    return undefined;
  },
};
