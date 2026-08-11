import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";

import {
  createEmptyPoiEditorDraft,
  poiLocales,
  type PoiCategoryDetailsDraft,
  type PoiEditorDraft,
} from "./poi-editor-draft";
import {
  PoiEditorScreen,
  toPoiEditorSection,
  type PoiEditorDictionaries,
} from "./poi-editor-screen";

const dictionaries: PoiEditorDictionaries = {
  cities: [{ label: "北京", value: "beijing" }],
  experienceCategories: [{ label: "文化体验", value: "culture" }],
  facilities: [
    { label: "无障碍通道", value: "accessible" },
    { label: "停车场", value: "parking" },
  ],
  mediaAssets: [
    { label: "故宫正门", value: "media-gate" },
    { label: "故宫全景", value: "media-panorama" },
  ],
  museumTypes: [{ label: "历史博物馆", value: "history" }],
  poiTypes: [{ label: "宫殿", value: "palace" }],
  restaurantCuisines: [{ label: "北京菜", value: "beijing-cuisine" }],
  shoppingTypes: [{ label: "购物中心", value: "mall" }],
};

function draftFor(
  category: PoiCategoryDetailsDraft["category"] = "attraction",
): PoiEditorDraft {
  const draft = createEmptyPoiEditorDraft(category);
  draft.cityId = "beijing";
  draft.translations.zh.name = "故宫博物院";
  draft.translations.zh.summary = "明清皇家宫殿";
  draft.translations.zh.description = "当前表单中的完整介绍";
  draft.translations.zh.address = "北京市东城区";
  return draft;
}

function renderEditor(
  options: Partial<Parameters<typeof PoiEditorScreen>[0]> = {},
) {
  return render(
    <PoiEditorScreen
      categoryLocked
      dictionaries={dictionaries}
      initialDraft={draftFor()}
      onNavigate={() => undefined}
      status="draft"
      statusLog={[
        {
          actorName: "运营员甲",
          at: "2026-08-11 14:30",
          fromStatus: "offline",
          requestId: "req-1001",
          toStatus: "draft",
        },
      ]}
      version={7}
      {...options}
    />,
  );
}

afterEach(() => {
  vi.restoreAllMocks();
  vi.unstubAllGlobals();
});

describe("PoiEditorScreen", () => {
  it("navigates all configuration groups and renders common fields with a locked existing category", async () => {
    const user = userEvent.setup();
    renderEditor();

    const navigation = screen.getByRole("navigation", { name: "POI 配置" });
    for (const section of [
      "基础信息",
      "多语言内容",
      "媒体",
      "设施",
      "状态日志",
    ]) {
      expect(
        within(navigation).getByRole("button", { name: section }),
      ).toBeVisible();
    }
    expect(screen.getByRole("heading", { name: "基础信息" })).toBeVisible();
    expect(screen.getByRole("combobox", { name: "POI 主类型" })).toBeDisabled();
    expect(screen.getByRole("combobox", { name: "所属城市" })).toBeVisible();
    expect(screen.getByRole("textbox", { name: "纬度" })).toBeVisible();
    expect(screen.getByRole("textbox", { name: "经度" })).toBeVisible();
    expect(screen.getByRole("textbox", { name: "参考价格" })).toBeVisible();
    expect(screen.getByRole("textbox", { name: "默认排序" })).toBeVisible();

    await user.click(
      within(navigation).getByRole("button", { name: "多语言内容" }),
    );
    expect(screen.getByRole("heading", { name: "多语言内容" })).toBeVisible();
  });

  it.each([
    ["attraction", ["景点子类型", "建议游览时长"]],
    ["restaurant", ["菜系", "价格等级", "清真餐厅", "素食选项"]],
    ["museum", ["博物馆子类型"]],
    ["shopping", ["商城类型", "代表品牌", "设有餐饮区", "提供停车场"]],
    ["experience", ["体验类别", "体验时长"]],
    ["embassy", ["国家代码", "机构类型", "紧急电话", "签证服务"]],
  ] as const)(
    "renders only the %s category-specific section",
    (category, labels) => {
      renderEditor({ initialDraft: draftFor(category) });

      for (const label of labels) {
        expect(screen.getByLabelText(label)).toBeVisible();
      }
      expect(screen.getByTestId("category-fields")).toHaveAttribute(
        "data-category",
        category,
      );
    },
  );

  it("allows category selection before creation and replaces the category branch", async () => {
    const user = userEvent.setup();
    const changedDrafts: PoiEditorDraft[] = [];
    renderEditor({
      categoryLocked: false,
      onDraftChange: (draft) => changedDrafts.push(draft),
    });

    const category = screen.getByRole("combobox", { name: "POI 主类型" });
    expect(category).toBeEnabled();
    await user.click(category);
    await user.click(screen.getByRole("option", { name: "餐厅" }));

    expect(screen.getByTestId("category-fields")).toHaveAttribute(
      "data-category",
      "restaurant",
    );
    expect(screen.getByLabelText("菜系")).toBeVisible();
    await waitFor(() =>
      expect(changedDrafts.at(-1)?.categoryDetails).toEqual({
        category: "restaurant",
        cuisineId: "",
        isHalal: false,
        isVegetarian: false,
        priceRange: "",
      }),
    );
  });

  it("adds and removes incomplete opening periods without coercing time input", async () => {
    const user = userEvent.setup();
    renderEditor();

    expect(screen.queryByTestId("opening-period")).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "添加开放时段" }));
    expect(screen.getByTestId("opening-period")).toBeVisible();
    await user.type(screen.getByRole("textbox", { name: "开始时间" }), "09:30");
    await user.type(screen.getByRole("textbox", { name: "结束时间" }), "01:15");
    await user.click(screen.getByRole("checkbox", { name: "跨越午夜" }));
    expect(screen.getByRole("textbox", { name: "开始时间" })).toHaveValue(
      "09:30",
    );
    expect(screen.getByRole("checkbox", { name: "跨越午夜" })).toBeChecked();

    await user.click(screen.getByRole("button", { name: "移除开放时段 1" }));
    expect(screen.queryByTestId("opening-period")).not.toBeInTheDocument();
  });

  it("switches all 13 locales and derives completion from required translation fields", async () => {
    const user = userEvent.setup();
    renderEditor();
    await user.click(screen.getByRole("button", { name: "多语言内容" }));

    expect(screen.getByText("1 / 13 已完成")).toBeVisible();
    const localeTabs = screen.getAllByRole("tab");
    expect(localeTabs).toHaveLength(13);
    for (const tab of localeTabs) {
      expect(
        document.getElementById(tab.getAttribute("aria-controls")!),
      ).not.toBeNull();
    }
    expect(screen.getByRole("textbox", { name: "名称" })).toHaveValue("");

    await user.click(screen.getByRole("tab", { name: "简体中文" }));
    expect(screen.getByRole("textbox", { name: "名称" })).toHaveValue(
      "故宫博物院",
    );
    expect(poiLocales).toHaveLength(13);
  });

  it("reorders and removes existing media relations and edits locale alt text", async () => {
    const user = userEvent.setup();
    const draft = draftFor();
    draft.media = [
      {
        altTextByLocale: Object.fromEntries(
          poiLocales.map((locale) => [locale, ""]),
        ) as Record<(typeof poiLocales)[number], string>,
        mediaAssetId: "media-gate",
        purpose: "cover",
        sortOrder: 0,
      },
      {
        altTextByLocale: Object.fromEntries(
          poiLocales.map((locale) => [locale, ""]),
        ) as Record<(typeof poiLocales)[number], string>,
        mediaAssetId: "media-panorama",
        purpose: "gallery",
        sortOrder: 1,
      },
    ];
    renderEditor({ initialDraft: draft });
    await user.click(screen.getByRole("button", { name: "媒体" }));

    const relations = screen.getAllByTestId("media-relation");
    expect(relations[0]).toHaveTextContent("media-gate");
    await user.click(
      screen.getByRole("button", { name: "上移 media-panorama" }),
    );
    expect(screen.getAllByTestId("media-relation")[0]).toHaveTextContent(
      "media-panorama",
    );
    await user.type(
      screen.getAllByRole("textbox", { name: "简体中文替代文本" })[0]!,
      "故宫全景",
    );
    expect(
      screen.getAllByRole("textbox", { name: "简体中文替代文本" })[0],
    ).toHaveValue("故宫全景");
    await user.click(screen.getByRole("button", { name: "移除 media-gate" }));
    expect(screen.getAllByTestId("media-relation")).toHaveLength(1);
    expect(screen.queryByText("上传媒体")).not.toBeInTheDocument();
  });

  it("updates facility relations and keeps the status log immutable", async () => {
    const user = userEvent.setup();
    renderEditor();
    await user.click(screen.getByRole("button", { name: "设施" }));
    await user.click(screen.getByRole("checkbox", { name: "无障碍通道" }));
    expect(screen.getByRole("checkbox", { name: "无障碍通道" })).toBeChecked();

    await user.click(screen.getByRole("button", { name: "状态日志" }));
    const statusLog = screen.getByRole("region", { name: "状态日志" });
    expect(within(statusLog).getByText("运营员甲")).toBeVisible();
    expect(within(statusLog).getByText(/req-1001/)).toBeVisible();
    expect(within(statusLog).getByText("版本 7")).toBeVisible();
    expect(screen.queryByRole("textbox")).not.toBeInTheDocument();
  });

  it("changes preview language from the local form and toggles the read-only preview", async () => {
    const user = userEvent.setup();
    renderEditor();

    expect(
      screen.getByRole("complementary", { name: "草稿预览" }),
    ).toHaveTextContent("未填写名称");
    await user.click(screen.getByRole("combobox", { name: "预览语言" }));
    await user.click(screen.getByRole("option", { name: "简体中文" }));
    expect(
      screen.getByRole("complementary", { name: "草稿预览" }),
    ).toHaveTextContent("故宫博物院");

    await user.click(screen.getByRole("button", { name: "切换草稿预览" }));
    expect(
      screen.queryByRole("complementary", { name: "草稿预览" }),
    ).not.toBeInTheDocument();
    await user.click(screen.getByRole("button", { name: "切换草稿预览" }));
    expect(
      screen.getByRole("complementary", { name: "草稿预览" }),
    ).toBeVisible();
  });

  it("starts with the preview collapsed at the narrow desktop breakpoint while the form remains operable", async () => {
    const user = userEvent.setup();
    vi.stubGlobal("matchMedia", (query: string) => ({
      addEventListener: vi.fn(),
      matches: query === "(max-width: 1199px)",
      media: query,
      onchange: null,
      removeEventListener: vi.fn(),
    }));
    renderEditor();

    await waitFor(() =>
      expect(
        screen.queryByRole("complementary", { name: "草稿预览" }),
      ).not.toBeInTheDocument(),
    );
    expect(screen.getByRole("textbox", { name: "参考价格" })).toBeEnabled();
    await user.click(screen.getByRole("button", { name: "切换草稿预览" }));
    expect(
      screen.getByRole("complementary", { name: "草稿预览" }),
    ).toBeVisible();
  });

  it("marks edits dirty, blocks browser unload, and confirms same-origin application navigation", async () => {
    const user = userEvent.setup();
    const confirmNavigation = vi.fn(() => false);
    const onNavigate = vi.fn();
    renderEditor({ confirmNavigation, onNavigate });

    expect(screen.getByText("所有更改已保存")).toBeVisible();
    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");
    expect(screen.getByText("有未保存的更改")).toBeVisible();

    const beforeUnload = new Event("beforeunload", { cancelable: true });
    expect(window.dispatchEvent(beforeUnload)).toBe(false);

    await user.click(screen.getByRole("link", { name: "返回 POI 列表" }));
    expect(confirmNavigation).toHaveBeenCalledWith("/admin/pois");
    expect(onNavigate).not.toHaveBeenCalled();

    confirmNavigation.mockReturnValue(true);
    await user.click(screen.getByRole("link", { name: "返回 POI 列表" }));
    expect(onNavigate).toHaveBeenCalledWith("/admin/pois");
  });

  it("routes stable field paths to known configuration groups without guessing unknown paths", () => {
    expect(toPoiEditorSection("translations.zh.name")).toBe("translations");
    expect(toPoiEditorSection("media.0.altText")).toBe("media");
    expect(toPoiEditorSection("location.latitude")).toBe("basic");
    expect(toPoiEditorSection("facilityIds")).toBe("facilities");
    expect(toPoiEditorSection("categoryDetails.cuisineId")).toBe("basic");
    expect(toPoiEditorSection("unexpected.field")).toBeUndefined();
  });
});
