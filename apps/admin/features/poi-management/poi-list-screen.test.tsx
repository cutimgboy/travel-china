import { fireEvent, render, screen, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";

import {
  fixturePoiListPage,
  fixturePoiListOverview,
  fixturePoiListPageWithoutOverview,
  poiAdminGatewayFixture,
} from "../../tests/fixtures/poi-admin-gateway.fixture";
import type { VersionedPoiAction } from "./poi-admin-gateway";
import type {
  PoiListCapabilities,
  PoiListItem,
  PoiListQuery,
} from "./poi-admin-model";
import { PoiListScreen, type PoiListScreenState } from "./poi-list-screen";

const query: PoiListQuery = {
  category: "restaurant",
  cityId: "beijing",
  cursor: "current-cursor",
  dictionaryId: "cuisine-seafood",
  facilityId: "parking",
  keyword: "海鲜",
  sort: "sortOrder",
  status: "draft",
};
const queryWithoutCursor = {
  category: "restaurant",
  cityId: "beijing",
  dictionaryId: "cuisine-seafood",
  facilityId: "parking",
  keyword: "海鲜",
  sort: "sortOrder" as const,
  status: "draft" as const,
};

function renderScreen(
  state: PoiListScreenState,
  options: Partial<Parameters<typeof PoiListScreen>[0]> = {},
) {
  return render(
    <PoiListScreen
      capabilities={poiAdminGatewayFixture.listCapabilities}
      onDeleteConfirm={() => undefined}
      onOfflineConfirm={() => undefined}
      onPoiNavigate={() => undefined}
      onPublishConfirm={() => undefined}
      onQueryChange={() => undefined}
      query={query}
      state={state}
      {...options}
    />,
  );
}

describe("PoiListScreen", () => {
  it("renders all six POI category tabs and the server-provided status overview", () => {
    renderScreen({ kind: "ready", page: fixturePoiListPage });

    expect(screen.getAllByRole("tab")).toHaveLength(7);
    for (const category of [
      "景点",
      "餐厅",
      "博物馆",
      "商城",
      "体验",
      "大使馆",
    ]) {
      expect(screen.getByRole("tab", { name: category })).toBeVisible();
    }
    expect(screen.getByRole("tab", { name: "全部 POI" })).toBeVisible();
    expect(screen.getByText("42")).toBeVisible();
    expect(screen.getByText("待补翻译")).toBeVisible();
  });

  it("reports complete URL queries for category, filter, sort, and cursor changes without filtering loaded rows", async () => {
    const user = userEvent.setup();
    const changes: PoiListQuery[] = [];
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      { onQueryChange: (next) => changes.push(next) },
    );

    await user.click(screen.getByRole("tab", { name: "博物馆" }));
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      category: "museum",
    });

    fireEvent.change(screen.getByRole("textbox", { name: "关键词" }), {
      target: { value: "博物馆" },
    });
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      keyword: "博物馆",
    });
    expect(screen.getByText("海鲜四季")).toBeVisible();

    fireEvent.change(screen.getByRole("textbox", { name: "城市 ID" }), {
      target: { value: "shanghai" },
    });
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      cityId: "shanghai",
    });

    await user.click(screen.getByRole("combobox", { name: "状态" }));
    await user.click(screen.getByRole("option", { name: "已上线" }));
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      status: "online",
    });

    fireEvent.change(screen.getByRole("textbox", { name: "字典 ID" }), {
      target: { value: "cuisine-local" },
    });
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      dictionaryId: "cuisine-local",
    });

    fireEvent.change(screen.getByRole("textbox", { name: "设施 ID" }), {
      target: { value: "wifi" },
    });
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      facilityId: "wifi",
    });

    await user.click(screen.getByRole("combobox", { name: "排序" }));
    await user.click(screen.getByRole("option", { name: "最近更新" }));
    expect(changes.at(-1)).toEqual({
      ...queryWithoutCursor,
      sort: "updatedAt",
    });

    await user.click(screen.getByRole("button", { name: "下一页" }));
    expect(changes.at(-1)).toEqual({ ...query, cursor: "cursor-next" });
  });

  it("keeps unsupported controls disabled with an accessible explanation", () => {
    const capabilities: PoiListCapabilities = {
      dictionaryFilter: false,
      facilityFilter: false,
      keywordFilter: false,
      overview: false,
      stableSort: false,
    };
    renderScreen({ kind: "ready", page: fixturePoiListPage }, { capabilities });

    expect(screen.getByRole("textbox", { name: "关键词" })).toBeDisabled();
    expect(screen.getByRole("textbox", { name: "字典 ID" })).toBeDisabled();
    expect(screen.getByRole("textbox", { name: "设施 ID" })).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "排序" })).toBeDisabled();
    expect(screen.getByText("当前服务尚不支持此筛选条件。")).toBeVisible();
    expect(screen.getAllByText("—")).toHaveLength(5);
  });

  it("does not require manufactured overview totals when ready data has none", () => {
    renderScreen(
      { kind: "ready", page: fixturePoiListPageWithoutOverview },
      {
        capabilities: {
          ...poiAdminGatewayFixture.listCapabilities,
          overview: false,
        },
      },
    );

    expect(fixturePoiListPageWithoutOverview).not.toHaveProperty("overview");
    expect(screen.getAllByText("—")).toHaveLength(5);
  });

  it("retains available server overview for an empty result", () => {
    renderScreen({
      kind: "empty",
      overview: fixturePoiListOverview,
    });

    expect(screen.getByText("42")).toBeVisible();
    expect(screen.queryByText("海鲜四季")).not.toBeInTheDocument();
  });

  it("navigates through the row action and confirms destructive deletion", async () => {
    const user = userEvent.setup();
    const navigated: string[] = [];
    const deleted: string[] = [];
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      {
        onDeleteConfirm: (poi) => {
          deleted.push(poi.id);
        },
        onPoiNavigate: (poi) => navigated.push(poi.id),
      },
    );

    await user.click(screen.getByRole("button", { name: "编辑 海鲜四季" }));
    expect(navigated).toEqual(["poi-haixian"]);

    await user.click(screen.getByRole("button", { name: "删除 海鲜四季" }));
    expect(screen.getByRole("dialog", { name: "删除 POI" })).toBeVisible();
    expect(screen.getByRole("dialog", { name: "删除 POI" })).toHaveTextContent(
      "海鲜四季",
    );
    await user.click(screen.getByRole("button", { name: "确认删除" }));
    expect(deleted).toEqual(["poi-haixian"]);
  });

  it("offers publish for non-online rows and offline for online rows through confirmation dialogs", async () => {
    const user = userEvent.setup();
    const published = vi.fn();
    const offlined = vi.fn();
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      {
        createIdempotencyKey: () => "status-action-key",
        onOfflineConfirm: offlined,
        onPublishConfirm: published,
      },
    );

    expect(screen.getByRole("button", { name: "下线 海鲜四季" })).toBeVisible();
    expect(
      screen.getByRole("button", { name: "发布 海派博物馆" }),
    ).toBeVisible();

    await user.click(screen.getByRole("button", { name: "发布 海派博物馆" }));
    expect(screen.getByRole("dialog", { name: "发布 POI" })).toHaveTextContent(
      "海派博物馆",
    );
    await user.click(screen.getByRole("button", { name: "确认发布" }));
    expect(published).toHaveBeenCalledWith(fixturePoiListPage.items[1], {
      idempotencyKey: "status-action-key",
      poiId: "poi-museum",
      version: 2,
    });

    await user.click(screen.getByRole("button", { name: "下线 海鲜四季" }));
    expect(screen.getByRole("dialog", { name: "下线 POI" })).toHaveTextContent(
      "海鲜四季",
    );
    await user.click(screen.getByRole("button", { name: "确认下线" }));
    expect(offlined).toHaveBeenCalledWith(fixturePoiListPage.items[0], {
      idempotencyKey: "status-action-key",
      poiId: "poi-haixian",
      version: 3,
    });
  });

  it("submits a status action once and exposes conflicts after closing confirmation", async () => {
    const user = userEvent.setup();
    let rejectPublish!: (reason: unknown) => void;
    const onPublishConfirm = vi.fn(
      () =>
        new Promise<void>((_resolve, reject) => {
          rejectPublish = reject;
        }),
    );
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      { onPublishConfirm },
    );

    await user.click(screen.getByRole("button", { name: "发布 海派博物馆" }));
    const confirm = screen.getByRole("button", { name: "确认发布" });
    await user.click(confirm);
    await user.click(confirm);
    expect(onPublishConfirm).toHaveBeenCalledOnce();
    expect(confirm).toBeDisabled();

    rejectPublish({ kind: "conflict", requestId: "req-publish-conflict" });
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "内容版本已变化，请刷新列表后重试。请求 ID：req-publish-conflict",
    );
    expect(
      screen.queryByRole("dialog", { name: "发布 POI" }),
    ).not.toBeInTheDocument();
  });

  it("maps an unauthorized status action to the stable session state", async () => {
    const user = userEvent.setup();
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      {
        onOfflineConfirm: vi.fn().mockRejectedValue({
          kind: "unauthorized",
          requestId: "req-offline-session",
        }),
      },
    );

    await user.click(screen.getByRole("button", { name: "下线 海鲜四季" }));
    await user.click(screen.getByRole("button", { name: "确认下线" }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "管理员会话已失效",
    );
    expect(screen.queryByText("海鲜四季")).not.toBeInTheDocument();
  });

  it("submits deletion once with the row version and a non-empty idempotency key", async () => {
    const user = userEvent.setup();
    let resolveDelete!: () => void;
    const onDeleteConfirm = vi.fn(
      (poi: PoiListItem, command: VersionedPoiAction) => {
        void poi;
        void command;
        return new Promise<void>((resolve) => {
          resolveDelete = resolve;
        });
      },
    );
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      { onDeleteConfirm },
    );

    await user.click(screen.getByRole("button", { name: "删除 海鲜四季" }));
    const confirm = screen.getByRole("button", { name: "确认删除" });
    await user.click(confirm);
    await user.click(confirm);

    expect(onDeleteConfirm).toHaveBeenCalledOnce();
    expect(onDeleteConfirm).toHaveBeenCalledWith(fixturePoiListPage.items[0], {
      idempotencyKey: expect.any(String),
      poiId: "poi-haixian",
      version: 3,
    });
    expect(onDeleteConfirm.mock.calls[0]?.[1].idempotencyKey).not.toHaveLength(
      0,
    );
    expect(confirm).toBeDisabled();
    resolveDelete();
  });

  it("closes the delete confirmation before surfacing a non-session failure", async () => {
    const user = userEvent.setup();
    renderScreen(
      { kind: "ready", page: fixturePoiListPage },
      {
        onDeleteConfirm: vi.fn().mockRejectedValue({
          kind: "service",
          requestId: "req-delete-service",
          retryable: true,
        }),
      },
    );

    await user.click(screen.getByRole("button", { name: "删除 海鲜四季" }));
    await user.click(
      within(screen.getByRole("dialog", { name: "删除 POI" })).getByRole(
        "button",
        { name: "确认删除" },
      ),
    );

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "服务暂时不可用，请稍后重试",
    );
    expect(
      screen.queryByRole("dialog", { name: "删除 POI" }),
    ).not.toBeInTheDocument();
  });

  it.each([
    ["unauthorized", "管理员会话已失效", "返回管理后台入口"],
    ["forbidden", "当前管理员无权访问 POI 数据中心", "返回管理后台首页"],
  ] as const)(
    "renders dedicated %s instructions and an explicit action",
    async (kind, instruction, actionLabel) => {
      const user = userEvent.setup();
      const onSessionAction = vi.fn();
      renderScreen({ kind }, { onSessionAction });

      expect(screen.getByRole("alert")).toHaveTextContent(instruction);
      await user.click(screen.getByRole("button", { name: actionLabel }));
      expect(onSessionAction).toHaveBeenCalledWith({ kind });
    },
  );

  it.each<PoiListScreenState>([
    { kind: "loading" },
    { kind: "empty" },
    { kind: "error", message: "POI 数据暂时不可用" },
    { kind: "unauthorized" },
    { kind: "forbidden" },
  ])("renders the %s state without stale rows", (state) => {
    renderScreen(state);

    if (state.kind === "loading") {
      expect(screen.getByText("POI 加载中")).toBeVisible();
    } else if (state.kind === "empty") {
      expect(screen.getByText("暂无 POI")).toBeVisible();
    } else if (state.kind === "error") {
      expect(screen.getByRole("alert")).toHaveTextContent(state.message);
    } else if (state.kind === "unauthorized") {
      expect(screen.getByText("管理员会话已失效")).toBeVisible();
    } else {
      expect(screen.getByText("当前管理员无权访问 POI 数据中心")).toBeVisible();
    }
    expect(screen.queryByText("海鲜四季")).not.toBeInTheDocument();
  });
});
