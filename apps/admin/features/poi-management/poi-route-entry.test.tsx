import { render, screen } from "@testing-library/react";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { PoiAdminGateway } from "./poi-admin-gateway";
import { createEmptyPoiEditorDraft } from "./poi-editor-draft";
import { PoiEditorRoute } from "./poi-route-entry";

const router = {
  push: vi.fn(),
  replace: vi.fn(),
};

vi.mock("next/navigation", () => ({
  useRouter: () => router,
}));

function routeGateway(
  overrides: Partial<PoiAdminGateway> = {},
): PoiAdminGateway {
  return {
    async createDraft(draft) {
      return { draft, id: "created", status: "draft", version: 1 };
    },
    async list() {
      return { items: [], total: 0 };
    },
    listCapabilities: {
      dictionaryFilter: true,
      facilityFilter: true,
      keywordFilter: true,
      overview: true,
      stableSort: true,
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
        experienceCategories: [],
        facilities: [],
        mediaAssets: [],
        poiTypes: [],
        restaurantCuisines: [],
        shoppingTypes: [],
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
    async softDelete() {},
    ...overrides,
  };
}

describe("PoiEditorRoute", () => {
  beforeEach(() => {
    router.push.mockReset();
    router.replace.mockReset();
  });

  it("constructs a new editor exclusively through the injected feature Gateway", async () => {
    const loadEditorOptions = vi.fn(async () => ({
      cities: [],
      experienceCategories: [],
      facilities: [],
      mediaAssets: [],
      poiTypes: [],
      restaurantCuisines: [],
      shoppingTypes: [],
    }));
    render(
      <PoiEditorRoute
        category="attraction"
        cityId="seeded-city"
        gateway={routeGateway({ loadEditorOptions })}
      />,
    );

    expect(
      await screen.findByRole("heading", { name: "POI 编辑器" }),
    ).toBeVisible();
    expect(loadEditorOptions).toHaveBeenCalledTimes(1);
  });

  for (const state of ["unauthorized", "forbidden", "notFound"] as const) {
    it(`renders the distinct ${state} editor-load state`, async () => {
      const gateway = routeGateway({
        loadEditor: vi.fn(async () => {
          throw { kind: state, requestId: `request-${state}` };
        }),
      });
      render(<PoiEditorRoute gateway={gateway} poiId="missing-poi" />);

      const expected = {
        forbidden: "当前管理员无权加载此 POI 编辑器。",
        notFound: "POI 不存在或已被删除。",
        unauthorized: "请先验证管理员身份后再加载 POI 编辑器。",
      }[state];
      expect(await screen.findByRole("alert")).toHaveTextContent(expected);
    });
  }
});
