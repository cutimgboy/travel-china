import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { beforeEach, describe, expect, it, vi } from "vitest";

import type { PoiAdminGateway } from "./poi-admin-gateway";
import { createEmptyPoiEditorDraft } from "./poi-editor-draft";
import { PoiEditorRoute, PoiListRoute } from "./poi-route-entry";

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

describe("PoiListRoute", () => {
  it("runs row publication through the injected Gateway and reloads the authoritative list", async () => {
    const user = userEvent.setup();
    const list = vi.fn(async () => ({
      items: [
        {
          category: "museum" as const,
          cityId: "shanghai",
          id: "poi-museum",
          name: "海派博物馆",
          sortOrder: 20,
          status: "draft" as const,
          updatedAt: "2026-08-10T07:00:00Z",
          version: 2,
        },
      ],
      overview: {
        all: 1,
        draft: 1,
        offline: 0,
        online: 0,
        translationMissing: 0,
      },
      total: 1,
    }));
    const publish = vi.fn(async (command) => ({
      draft: createEmptyPoiEditorDraft("museum"),
      id: command.poiId,
      status: "online" as const,
      version: command.version + 1,
    }));
    render(
      <PoiListRoute
        gateway={routeGateway({ list, publish })}
        query={{ sort: "sortOrder" }}
      />,
    );

    await user.click(
      await screen.findByRole("button", { name: "发布 海派博物馆" }),
    );
    await user.click(screen.getByRole("button", { name: "确认发布" }));

    expect(publish).toHaveBeenCalledWith({
      idempotencyKey: expect.any(String),
      poiId: "poi-museum",
      version: 2,
    });
    await waitFor(() => expect(list).toHaveBeenCalledTimes(2));
  });
});
