import { render, screen, waitFor, within } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import type { MouseEvent as ReactMouseEvent, ReactNode } from "react";
import { afterEach, describe, expect, it, vi } from "vitest";

import type {
  PoiAdminGateway,
  SavePoiDraftCommand,
  VersionedPoiAction,
} from "./poi-admin-gateway";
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
  draft.translations.zh.seoTitle = "故宫博物院旅行指南";
  draft.translations.zh.seoDescription = "了解故宫博物院的开放信息与游览建议";
  return draft;
}

function editorProps(
  options: Partial<Parameters<typeof PoiEditorScreen>[0]> = {},
): Parameters<typeof PoiEditorScreen>[0] {
  return {
    categoryLocked: true,
    dictionaries,
    gateway: createActionGateway(),
    initialDraft: draftFor(),
    onNavigate: () => undefined,
    onReload: () => undefined,
    poiId: "poi-forbidden-city",
    status: "draft",
    statusLog: [
      {
        actorName: "运营员甲",
        afterVersion: 7,
        at: "2026-08-11 14:30",
        beforeVersion: 6,
        fromStatus: "offline",
        requestId: "req-1001",
        toStatus: "draft",
      },
    ],
    version: 7,
    ...options,
  };
}

type EditorActionGateway = Pick<
  PoiAdminGateway,
  "offline" | "publish" | "saveDraft"
>;

function createActionGateway(
  overrides: Partial<EditorActionGateway> = {},
): EditorActionGateway {
  return {
    async offline(command: { version: number }) {
      return {
        draft: draftFor(),
        id: "poi-forbidden-city",
        status: "offline",
        version: command.version + 1,
      };
    },
    async publish(command: { version: number }) {
      return {
        draft: draftFor(),
        id: "poi-forbidden-city",
        status: "online",
        version: command.version + 1,
      };
    },
    async saveDraft(command: { draft: PoiEditorDraft; version: number }) {
      return {
        draft: command.draft,
        id: "poi-forbidden-city",
        status: "draft",
        version: command.version + 1,
      };
    },
    ...overrides,
  };
}

function renderEditor(
  options: Partial<Parameters<typeof PoiEditorScreen>[0]> = {},
  surroundingContent?: ReactNode,
) {
  return render(
    <>
      {surroundingContent}
      <PoiEditorScreen {...editorProps(options)} />
    </>,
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
    expect(screen.getByRole("textbox", { name: "SEO 标题" })).toBeRequired();
    expect(screen.getByRole("textbox", { name: "SEO 描述" })).toBeRequired();
  });

  it("allows incomplete locale panels to submit through the draft form without native validation blocking", async () => {
    const user = userEvent.setup();
    renderEditor();
    await user.click(screen.getByRole("button", { name: "多语言内容" }));
    expect(screen.getByRole("textbox", { name: "名称" })).toHaveValue("");
    const form = screen.getByRole("form", { name: "POI 草稿表单" });
    const submit = vi.fn((event: Event) => event.preventDefault());
    form.addEventListener("submit", submit);

    (form as HTMLFormElement).requestSubmit();

    expect(submit).toHaveBeenCalledOnce();
  });

  it("shows accessible Zod hints after malformed coordinate, money, phone, email, and URL input", async () => {
    const user = userEvent.setup();
    renderEditor({ initialDraft: draftFor("embassy") });

    const latitude = screen.getByRole("textbox", { name: "纬度" });
    await user.type(latitude, "91");
    await user.tab();
    expect(await screen.findByText("请输入有效坐标")).toBeVisible();
    expect(latitude).toHaveAttribute("aria-invalid", "true");

    const price = screen.getByRole("textbox", { name: "参考价格" });
    await user.type(price, "12.3.4");
    await user.tab();
    expect(await screen.findByText("请输入有效金额")).toBeVisible();
    expect(price).toHaveAttribute("aria-invalid", "true");

    const phone = screen.getByRole("textbox", { name: "联系电话" });
    await user.type(phone, "not-a-phone");
    await user.tab();
    expect(await screen.findByText("请输入有效电话号码")).toBeVisible();
    expect(phone).toHaveAttribute("aria-invalid", "true");

    const emergencyPhone = screen.getByRole("textbox", { name: "紧急电话" });
    await user.type(emergencyPhone, "also-broken");
    await user.tab();
    expect(emergencyPhone).toHaveAttribute("aria-invalid", "true");

    const email = screen.getByRole("textbox", { name: "邮箱" });
    await user.type(email, "broken@email");
    await user.tab();
    expect(await screen.findByText("请输入有效邮箱")).toBeVisible();
    expect(email).toHaveAttribute("aria-invalid", "true");

    const website = screen.getByRole("textbox", { name: "官网" });
    await user.type(website, "not a url");
    await user.tab();
    expect(
      (await screen.findAllByText("请输入有效网址")).length,
    ).toBeGreaterThan(0);
    expect(website).toHaveAttribute("aria-invalid", "true");

    const appointment = screen.getByRole("textbox", {
      name: "签证预约网址",
    });
    await user.type(appointment, "still not a url");
    await user.tab();
    expect(appointment).toHaveAttribute("aria-invalid", "true");
  });

  it("reorders and removes existing media relations and edits locale alt text", async () => {
    const user = userEvent.setup();
    const draft = draftFor();
    const changedDrafts: PoiEditorDraft[] = [];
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
    renderEditor({
      initialDraft: draft,
      onDraftChange: (nextDraft) => changedDrafts.push(nextDraft),
    });
    await user.click(screen.getByRole("button", { name: "媒体" }));

    const relations = screen.getAllByTestId("media-relation");
    expect(relations[0]).toHaveTextContent("media-gate");
    await user.click(
      screen.getByRole("button", { name: "上移 media-panorama" }),
    );
    expect(screen.getAllByTestId("media-relation")[0]).toHaveTextContent(
      "media-panorama",
    );
    await waitFor(() =>
      expect(changedDrafts.at(-1)?.media).toEqual([
        expect.objectContaining({
          mediaAssetId: "media-panorama",
          purpose: "cover",
          sortOrder: 0,
        }),
        expect.objectContaining({
          mediaAssetId: "media-gate",
          purpose: "gallery",
          sortOrder: 1,
        }),
      ]),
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
    await waitFor(() =>
      expect(changedDrafts.at(-1)?.media).toEqual([
        expect.objectContaining({
          mediaAssetId: "media-panorama",
          purpose: "cover",
          sortOrder: 0,
        }),
      ]),
    );
    expect(screen.queryByText("上传媒体")).not.toBeInTheDocument();
  });

  it("accepts normally typed comma-separated representative brands and emits normalized values on blur", async () => {
    const user = userEvent.setup();
    const changedDrafts: PoiEditorDraft[] = [];
    renderEditor({
      initialDraft: draftFor("shopping"),
      onDraftChange: (draft) => changedDrafts.push(draft),
    });

    const brands = screen.getByRole("textbox", { name: "代表品牌" });
    await user.type(brands, "品牌甲, 品牌乙");
    expect(brands).toHaveValue("品牌甲, 品牌乙");
    await user.tab();

    await waitFor(() => {
      const details = changedDrafts.at(-1)?.categoryDetails;
      expect(details?.category).toBe("shopping");
      if (details?.category === "shopping") {
        expect(details.representativeBrands).toEqual(["品牌甲", "品牌乙"]);
      }
    });
  });

  it("keeps in-progress representative brands in RHF before blur", async () => {
    const user = userEvent.setup();
    const changedDrafts: PoiEditorDraft[] = [];
    renderEditor({
      initialDraft: draftFor("shopping"),
      onDraftChange: (draft) => changedDrafts.push(draft),
    });

    const brands = screen.getByRole("textbox", { name: "代表品牌" });
    await user.type(brands, "品牌甲, 品牌乙");

    expect(brands).toHaveFocus();
    expect(brands).toHaveValue("品牌甲, 品牌乙");
    expect(screen.getByText("有未保存的更改")).toBeVisible();
    await waitFor(() => {
      const details = changedDrafts.at(-1)?.categoryDetails;
      expect(details?.category).toBe("shopping");
      if (details?.category === "shopping") {
        expect(details.representativeBrands).toEqual(["品牌甲", "品牌乙"]);
      }
    });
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

  it("guards same-origin application anchors outside the editor while ignoring non-navigation anchor cases", async () => {
    const user = userEvent.setup();
    const confirmNavigation = vi.fn(() => false);
    const onNavigate = vi.fn();
    const ignoredNavigation = vi.fn(
      (event: ReactMouseEvent<HTMLAnchorElement>) => event.preventDefault(),
    );
    renderEditor(
      { confirmNavigation, onNavigate },
      <nav aria-label="外部管理导航">
        <a href="/admin/settings" onClick={(event) => event.preventDefault()}>
          外部同源链接
        </a>
        <a href="https://example.com/admin" onClick={ignoredNavigation}>
          跨域链接
        </a>
        <a href="/admin/settings" onClick={ignoredNavigation} target="_blank">
          新窗口链接
        </a>
        <a download href="/admin/export.csv" onClick={ignoredNavigation}>
          下载链接
        </a>
        <a href="#editor-section" onClick={ignoredNavigation}>
          页内锚点
        </a>
      </nav>,
    );

    expect(screen.getByText("所有更改已保存")).toBeVisible();
    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");
    expect(screen.getByText("有未保存的更改")).toBeVisible();

    const beforeUnload = new Event("beforeunload", { cancelable: true });
    expect(window.dispatchEvent(beforeUnload)).toBe(false);

    await user.click(screen.getByRole("link", { name: "外部同源链接" }));
    expect(confirmNavigation).toHaveBeenCalledWith("/admin/settings");
    expect(onNavigate).not.toHaveBeenCalled();

    confirmNavigation.mockReturnValue(true);
    await user.click(screen.getByRole("link", { name: "外部同源链接" }));
    expect(onNavigate).toHaveBeenCalledWith("/admin/settings");

    await user.click(screen.getByRole("link", { name: "跨域链接" }));
    await user.click(screen.getByRole("link", { name: "新窗口链接" }));
    await user.click(screen.getByRole("link", { name: "下载链接" }));
    await user.click(screen.getByRole("link", { name: "页内锚点" }));
    expect(ignoredNavigation).toHaveBeenCalledTimes(4);
    expect(confirmNavigation).toHaveBeenCalledTimes(2);
    expect(onNavigate).toHaveBeenCalledTimes(1);
  });

  it("cleans up browser and application navigation guards when the editor unmounts", async () => {
    const user = userEvent.setup();
    const confirmNavigation = vi.fn(() => false);
    const view = renderEditor({ confirmNavigation });
    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");

    expect(
      window.dispatchEvent(new Event("beforeunload", { cancelable: true })),
    ).toBe(false);
    view.unmount();
    expect(
      window.dispatchEvent(new Event("beforeunload", { cancelable: true })),
    ).toBe(true);

    const link = document.createElement("a");
    link.href = "/admin/settings";
    link.addEventListener("click", (event) => event.preventDefault());
    document.body.append(link);
    link.click();
    link.remove();
    expect(confirmNavigation).not.toHaveBeenCalled();
  });

  it("resets to a genuinely new authoritative version without erasing local edits on ordinary rerender", async () => {
    const user = userEvent.setup();
    const initialDraft = draftFor();
    const view = render(
      <PoiEditorScreen {...editorProps({ initialDraft, version: 7 })} />,
    );

    const price = screen.getByRole("textbox", { name: "参考价格" });
    await user.type(price, "120");
    expect(price).toHaveValue("120");
    expect(screen.getByText("有未保存的更改")).toBeVisible();

    view.rerender(
      <PoiEditorScreen
        {...editorProps({
          initialDraft: structuredClone(initialDraft),
          version: 7,
        })}
      />,
    );
    expect(screen.getByRole("textbox", { name: "参考价格" })).toHaveValue(
      "120",
    );
    expect(screen.getByText("有未保存的更改")).toBeVisible();

    const savedDraft = draftFor();
    savedDraft.referencePrice = "168";
    savedDraft.translations.zh.name = "服务端保存后的名称";
    view.rerender(
      <PoiEditorScreen
        {...editorProps({ initialDraft: savedDraft, version: 8 })}
      />,
    );

    await waitFor(() =>
      expect(screen.getByRole("textbox", { name: "参考价格" })).toHaveValue(
        "168",
      ),
    );
    expect(screen.getByText("所有更改已保存")).toBeVisible();
    await user.click(screen.getByRole("combobox", { name: "预览语言" }));
    await user.click(screen.getByRole("option", { name: "简体中文" }));
    expect(
      screen.getByRole("complementary", { name: "草稿预览" }),
    ).toHaveTextContent("服务端保存后的名称");
  });

  it("routes stable field paths to known configuration groups without guessing unknown paths", () => {
    expect(toPoiEditorSection("translations.zh.name")).toBe("translations");
    expect(toPoiEditorSection("media.0.altText")).toBe("media");
    expect(toPoiEditorSection("location.latitude")).toBe("basic");
    expect(toPoiEditorSection("facilityIds")).toBe("facilities");
    expect(toPoiEditorSection("categoryDetails.cuisineId")).toBe("basic");
    expect(toPoiEditorSection("unexpected.field")).toBeUndefined();
  });

  it("saves one local draft with the current version and one non-empty idempotency key while blocking repeats", async () => {
    const user = userEvent.setup();
    let resolveSave!: (record: {
      draft: PoiEditorDraft;
      id: string;
      status: "draft";
      version: number;
    }) => void;
    const saveDraft = vi.fn((command: SavePoiDraftCommand) => {
      void command;
      return new Promise<{
        draft: PoiEditorDraft;
        id: string;
        status: "draft";
        version: number;
      }>((resolve) => {
        resolveSave = resolve;
      });
    });
    renderEditor({ gateway: createActionGateway({ saveDraft }) });

    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");
    const save = screen.getByRole("button", { name: "保存草稿" });
    await user.click(save);
    await user.click(save);

    expect(saveDraft).toHaveBeenCalledOnce();
    expect(saveDraft).toHaveBeenCalledWith(
      expect.objectContaining({
        draft: expect.objectContaining({ referencePrice: "120" }),
        idempotencyKey: expect.any(String),
        poiId: "poi-forbidden-city",
        version: 7,
      }),
    );
    expect(saveDraft.mock.calls[0]?.[0].idempotencyKey).not.toHaveLength(0);
    expect(save).toBeDisabled();

    const savedDraft = draftFor();
    savedDraft.referencePrice = "120";
    resolveSave({
      draft: savedDraft,
      id: "poi-forbidden-city",
      status: "draft",
      version: 8,
    });
    await waitFor(() => expect(screen.getByText("版本 8")).toBeVisible());
    expect(screen.getByText("所有更改已保存")).toBeVisible();
  });

  it.each([
    ["draft", "发布", "发布 POI", "publish", "online"],
    ["online", "下线", "下线 POI", "offline", "offline"],
  ] as const)(
    "requires an exact-name confirmation and blocks repeat %s submissions",
    async (status, actionLabel, dialogTitle, method, nextStatus) => {
      const user = userEvent.setup();
      let resolveAction!: (record: {
        draft: PoiEditorDraft;
        id: string;
        status: "online" | "offline";
        version: number;
      }) => void;
      const action = vi.fn((command: VersionedPoiAction) => {
        void command;
        return new Promise<{
          draft: PoiEditorDraft;
          id: string;
          status: "online" | "offline";
          version: number;
        }>((resolve) => {
          resolveAction = resolve;
        });
      });
      renderEditor({
        gateway: createActionGateway({ [method]: action }),
        status,
      });

      await user.click(screen.getByRole("button", { name: actionLabel }));
      const dialog = screen.getByRole("dialog", { name: dialogTitle });
      expect(dialog).toHaveTextContent("故宫博物院");
      const confirm = within(dialog).getByRole("button", {
        name: `确认${actionLabel}`,
      });
      await user.click(confirm);
      await user.click(confirm);

      expect(action).toHaveBeenCalledOnce();
      expect(action).toHaveBeenCalledWith({
        idempotencyKey: expect.any(String),
        poiId: "poi-forbidden-city",
        version: 7,
      });
      expect(action.mock.calls[0]?.[0].idempotencyKey).not.toHaveLength(0);
      expect(confirm).toBeDisabled();

      resolveAction({
        draft: draftFor(),
        id: "poi-forbidden-city",
        status: nextStatus,
        version: 8,
      });
      await waitFor(() => expect(screen.getByText("版本 8")).toBeVisible());
    },
  );

  it.each([
    [{ kind: "unauthorized", requestId: "req-401" }, "管理员会话已失效"],
    [{ kind: "forbidden", requestId: "req-403" }, "当前管理员无权执行此操作"],
    [{ kind: "notFound", requestId: "req-404" }, "POI 不存在或已被删除"],
    [{ kind: "conflict", requestId: "req-409" }, "内容版本已变化"],
    [
      {
        fieldErrors: [{ code: "required", field: "translations.zh.name" }],
        kind: "validation",
        requestId: "req-422",
      },
      "请补充简体中文名称",
    ],
    [
      { kind: "service", requestId: "req-503", retryable: true },
      "服务暂时不可用，请稍后重试",
    ],
    [
      { kind: "service", requestId: "req-500", retryable: false },
      "操作未完成，请联系支持人员",
    ],
  ] as const)(
    "preserves the dirty local name for the $kind action failure",
    async (failure, expectedMessage) => {
      const user = userEvent.setup();
      renderEditor({
        gateway: createActionGateway({
          saveDraft: vi.fn().mockRejectedValue(failure),
        }),
      });
      await user.click(screen.getByRole("button", { name: "多语言内容" }));
      await user.click(screen.getByRole("tab", { name: "简体中文" }));
      const name = screen.getByRole("textbox", { name: "名称" });
      await user.clear(name);
      await user.type(name, "尚未保存的本地名称");

      await user.click(screen.getByRole("button", { name: "保存草稿" }));

      if (failure.kind === "conflict") {
        expect(
          await screen.findByRole("dialog", { name: "内容版本已变化" }),
        ).toBeVisible();
      } else {
        expect(await screen.findByRole("alert")).toHaveTextContent(
          expectedMessage,
        );
      }
      expect(name).toHaveValue("尚未保存的本地名称");
      expect(screen.getByText("有未保存的更改")).toBeVisible();
    },
  );

  it("maps known validation paths to sections and keeps an unknown path only in the summary", async () => {
    const user = userEvent.setup();
    renderEditor({
      gateway: createActionGateway({
        saveDraft: vi.fn().mockRejectedValue({
          fieldErrors: [
            { code: "required", field: "translations.zh.name" },
            { code: "required", field: "media.0.altText" },
            { code: "required", field: "location.latitude" },
            { code: "required", field: "facilityIds" },
            { code: "required", field: "categoryDetails.cuisineId" },
            { code: "unsupported", field: "futureSection.unknown" },
          ],
          kind: "validation",
          requestId: "req-validation",
        }),
      }),
    });
    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");
    await user.click(screen.getByRole("button", { name: "保存草稿" }));

    const summary = await screen.findByRole("alert");
    expect(summary).toHaveTextContent("translations.zh.name");
    expect(summary).toHaveTextContent("media.0.altText");
    expect(summary).toHaveTextContent("location.latitude");
    expect(summary).toHaveTextContent("facilityIds");
    expect(summary).toHaveTextContent("categoryDetails.cuisineId");
    expect(summary).toHaveTextContent("futureSection.unknown");
    expect(
      within(summary).queryByRole("button", { name: /futureSection\.unknown/ }),
    ).not.toBeInTheDocument();

    await user.click(
      within(summary).getByRole("button", { name: /media\.0\.altText/ }),
    );
    expect(screen.getByRole("heading", { name: "媒体" })).toBeVisible();
  });

  it("warns that a failed save may be partial and reloads only after confirmation", async () => {
    const user = userEvent.setup();
    const confirmReload = vi.fn(() => false);
    const onReload = vi.fn();
    renderEditor({
      confirmReload,
      gateway: createActionGateway({
        saveDraft: vi.fn().mockRejectedValue({
          kind: "service",
          requestId: "req-partial",
          retryable: true,
        }),
      }),
      onReload,
    });
    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");
    await user.click(screen.getByRole("button", { name: "保存草稿" }));

    expect(
      await screen.findByText(/服务器可能已经保存了较早的部分内容/),
    ).toBeVisible();
    const reload = screen.getByRole("button", { name: "重新加载服务端内容" });
    await user.click(reload);
    expect(confirmReload).toHaveBeenCalledOnce();
    expect(onReload).not.toHaveBeenCalled();

    confirmReload.mockReturnValue(true);
    await user.click(reload);
    expect(onReload).toHaveBeenCalledOnce();
    expect(screen.getByRole("textbox", { name: "参考价格" })).toHaveValue(
      "120",
    );
  });

  it.each([
    [
      "draft",
      "发布",
      "发布 POI",
      "publish",
      {
        fieldErrors: [{ code: "required", field: "translations.zh.name" }],
        kind: "validation",
        requestId: "req-publish-validation",
      },
    ],
    [
      "online",
      "下线",
      "下线 POI",
      "offline",
      { kind: "conflict", requestId: "req-offline-conflict" },
    ],
  ] as const)(
    "closes the %s confirmation before surfacing a real %s failure",
    async (status, actionLabel, confirmationTitle, method, failure) => {
      const user = userEvent.setup();
      renderEditor({
        gateway: createActionGateway({
          [method]: vi.fn().mockRejectedValue(failure),
        }),
        status,
      });
      const price = screen.getByRole("textbox", { name: "参考价格" });
      await user.type(price, "120");

      await user.click(screen.getByRole("button", { name: actionLabel }));
      await user.click(
        within(
          screen.getByRole("dialog", { name: confirmationTitle }),
        ).getByRole("button", { name: `确认${actionLabel}` }),
      );

      if (failure.kind === "conflict") {
        expect(
          await screen.findByRole("dialog", { name: "内容版本已变化" }),
        ).toBeVisible();
        expect(screen.getAllByRole("dialog")).toHaveLength(1);
      } else {
        expect(await screen.findByRole("alert")).toHaveTextContent(
          "请补充简体中文名称",
        );
        expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
      }
      expect(
        screen.queryByRole("dialog", { name: confirmationTitle }),
      ).not.toBeInTheDocument();
      expect(price).toHaveValue("120");
    },
  );

  it("resets an equal-version route record by POI identity before actions can cross-write", async () => {
    const user = userEvent.setup();
    const draftA = draftFor();
    draftA.referencePrice = "100";
    draftA.translations.zh.name = "记录 A";
    const draftB = draftFor();
    draftB.referencePrice = "200";
    draftB.translations.zh.name = "记录 B";
    const view = render(
      <PoiEditorScreen
        {...editorProps({
          initialDraft: draftA,
          poiId: "poi-a",
          version: 7,
        })}
      />,
    );
    const price = screen.getByRole("textbox", { name: "参考价格" });
    await user.clear(price);
    await user.type(price, "125");

    view.rerender(
      <PoiEditorScreen
        {...editorProps({
          initialDraft: draftB,
          poiId: "poi-b",
          version: 7,
        })}
      />,
    );

    await waitFor(() =>
      expect(screen.getByRole("textbox", { name: "参考价格" })).toHaveValue(
        "200",
      ),
    );
    expect(screen.getByText("所有更改已保存")).toBeVisible();
  });

  it("ignores an old action response after the route record identity changes", async () => {
    const user = userEvent.setup();
    let resolveSave!: (record: {
      draft: PoiEditorDraft;
      id: string;
      status: "draft";
      version: number;
    }) => void;
    const saveDraft = vi.fn(
      () =>
        new Promise<{
          draft: PoiEditorDraft;
          id: string;
          status: "draft";
          version: number;
        }>((resolve) => {
          resolveSave = resolve;
        }),
    );
    const draftA = draftFor();
    draftA.referencePrice = "100";
    const draftB = draftFor();
    draftB.referencePrice = "200";
    draftB.translations.zh.name = "记录 B";
    const gateway = createActionGateway({ saveDraft });
    const view = render(
      <PoiEditorScreen
        {...editorProps({
          gateway,
          initialDraft: draftA,
          poiId: "poi-a",
          version: 7,
        })}
      />,
    );
    const price = screen.getByRole("textbox", { name: "参考价格" });
    await user.clear(price);
    await user.type(price, "125");
    await user.click(screen.getByRole("button", { name: "保存草稿" }));

    view.rerender(
      <PoiEditorScreen
        {...editorProps({
          gateway,
          initialDraft: draftB,
          poiId: "poi-b",
          version: 8,
        })}
      />,
    );
    await waitFor(() =>
      expect(screen.getByRole("textbox", { name: "参考价格" })).toHaveValue(
        "200",
      ),
    );

    const staleDraft = draftFor();
    staleDraft.referencePrice = "125";
    staleDraft.translations.zh.name = "记录 A 的旧响应";
    resolveSave({
      draft: staleDraft,
      id: "poi-a",
      status: "draft",
      version: 8,
    });

    await waitFor(() =>
      expect(screen.getByRole("button", { name: "保存草稿" })).toBeEnabled(),
    );
    expect(screen.getByRole("textbox", { name: "参考价格" })).toHaveValue(
      "200",
    );
    expect(screen.getByText("版本 8")).toBeVisible();
  });

  it("keeps edits made after Save dirty against the returned version and resubmits them", async () => {
    const user = userEvent.setup();
    let attempt = 0;
    let resolveFirstSave!: (record: {
      draft: PoiEditorDraft;
      id: string;
      status: "draft";
      version: number;
    }) => void;
    const saveDraft = vi.fn((command: SavePoiDraftCommand) => {
      attempt += 1;
      if (attempt === 1) {
        return new Promise<{
          draft: PoiEditorDraft;
          id: string;
          status: "draft";
          version: number;
        }>((resolve) => {
          resolveFirstSave = resolve;
        });
      }
      void command;
      return new Promise<never>(() => undefined);
    });
    renderEditor({ gateway: createActionGateway({ saveDraft }) });
    const price = screen.getByRole("textbox", { name: "参考价格" });
    await user.type(price, "120");
    await user.click(screen.getByRole("button", { name: "保存草稿" }));

    await user.clear(price);
    await user.type(price, "145");
    const savedDraft = draftFor();
    savedDraft.referencePrice = "120";
    resolveFirstSave({
      draft: savedDraft,
      id: "poi-forbidden-city",
      status: "draft",
      version: 8,
    });

    await waitFor(() => expect(screen.getByText("版本 8")).toBeVisible());
    expect(price).toHaveValue("145");
    expect(screen.getByText("有未保存的更改")).toBeVisible();
    const save = screen.getByRole("button", { name: "保存草稿" });
    expect(save).toBeEnabled();

    await user.click(save);
    expect(saveDraft).toHaveBeenCalledTimes(2);
    expect(saveDraft.mock.calls[1]?.[0]).toEqual(
      expect.objectContaining({
        draft: expect.objectContaining({ referencePrice: "145" }),
        poiId: "poi-forbidden-city",
        version: 8,
      }),
    );
  });

  it("keeps a session failure visible until a later action succeeds", async () => {
    const user = userEvent.setup();
    let resolveRetry!: (record: {
      draft: PoiEditorDraft;
      id: string;
      status: "draft";
      version: number;
    }) => void;
    let attempt = 0;
    const saveDraft = vi.fn((command: SavePoiDraftCommand) => {
      void command;
      attempt += 1;
      if (attempt === 1) {
        return Promise.reject({
          kind: "unauthorized",
          requestId: "req-session-sticky",
        });
      }
      return new Promise<{
        draft: PoiEditorDraft;
        id: string;
        status: "draft";
        version: number;
      }>((resolve) => {
        resolveRetry = resolve;
      });
    });
    renderEditor({ gateway: createActionGateway({ saveDraft }) });
    await user.type(screen.getByRole("textbox", { name: "参考价格" }), "120");
    await user.click(screen.getByRole("button", { name: "保存草稿" }));
    expect(await screen.findByRole("alert")).toHaveTextContent(
      "管理员会话已失效",
    );

    await user.click(screen.getByRole("button", { name: "保存草稿" }));
    expect(screen.getByRole("alert")).toHaveTextContent("管理员会话已失效");
    expect(screen.getByRole("button", { name: "保存草稿" })).toBeDisabled();

    const savedDraft = draftFor();
    savedDraft.referencePrice = "120";
    resolveRetry({
      draft: savedDraft,
      id: "poi-forbidden-city",
      status: "draft",
      version: 8,
    });
    await waitFor(() =>
      expect(screen.queryByText("管理员会话已失效")).not.toBeInTheDocument(),
    );
    expect(saveDraft.mock.calls[1]?.[0].poiId).toBe("poi-forbidden-city");
  });

  it.each([
    [
      { kind: "unauthorized", requestId: "req-nav-401" },
      "返回管理后台入口",
      "/admin",
    ],
    [
      { kind: "forbidden", requestId: "req-nav-403" },
      "返回 POI 列表",
      "/admin/pois",
    ],
  ] as const)(
    "guards dirty programmatic navigation for a $kind session failure",
    async (failure, actionLabel, destination) => {
      const user = userEvent.setup();
      const confirmNavigation = vi.fn(() => false);
      const onNavigate = vi.fn();
      renderEditor({
        confirmNavigation,
        gateway: createActionGateway({
          saveDraft: vi.fn().mockRejectedValue(failure),
        }),
        onNavigate,
      });
      const price = screen.getByRole("textbox", { name: "参考价格" });
      await user.type(price, "120");
      await user.click(screen.getByRole("button", { name: "保存草稿" }));
      await screen.findByRole("alert");

      await user.click(screen.getByRole("button", { name: actionLabel }));
      expect(confirmNavigation).toHaveBeenCalledWith(destination);
      expect(onNavigate).not.toHaveBeenCalled();
      expect(price).toHaveValue("120");

      confirmNavigation.mockReturnValue(true);
      await user.click(screen.getByRole("button", { name: actionLabel }));
      expect(onNavigate).toHaveBeenCalledWith(destination);
    },
  );
});
