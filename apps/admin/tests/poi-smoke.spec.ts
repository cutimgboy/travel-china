import { expect, test } from "@playwright/test";

const testSession = process.env.TRAVEL_CHINA_ADMIN_TEST_SESSION;
const cityId = process.env.TRAVEL_CHINA_POI_SMOKE_CITY_ID;
const preferredTypeId = process.env.TRAVEL_CHINA_POI_SMOKE_TYPE_ID;
const identityReady = testSession !== undefined && cityId !== undefined;

test.skip(
  !identityReady,
  "Backend test identity support and seeded POI references are not configured.",
);

test("real Admin POI lifecycle", async ({ context, page }) => {
  await context.addCookies([
    {
      domain: "127.0.0.1",
      httpOnly: true,
      name: "travel_china_admin_session",
      path: "/",
      sameSite: "Lax",
      secure: false,
      value: testSession!,
    },
  ]);

  await page.goto(`http://127.0.0.1:3001/admin/pois?cityId=${cityId}`);
  await expect(
    page.getByRole("heading", { name: "POI 数据中心" }),
  ).toBeVisible();
  const references = await page.evaluate(async () => {
    const loadPages = async <Item>(path: string): Promise<Item[]> => {
      const items: Item[] = [];
      let cursor: string | undefined;
      do {
        const url = new URL(path, window.location.origin);
        if (cursor !== undefined) url.searchParams.set("cursor", cursor);
        const response = await fetch(url);
        if (!response.ok) throw new Error(`Failed to load ${url.pathname}`);
        const body = (await response.json()) as {
          items: Item[];
          nextCursor?: string;
        };
        items.push(...body.items);
        cursor = body.nextCursor;
      } while (cursor !== undefined);
      return items;
    };
    const [dictionaries, editorReferences] = await Promise.all([
      loadPages<{
        applicableCategories: string[];
        id: string;
        kind: string;
        name: string;
      }>("/api/admin/v1/poi-dictionaries?locale=zh&limit=100"),
      loadPages<{ id: string; kind: string; name: string }>(
        "/api/admin/v1/poi-editor-references?locale=zh&limit=100",
      ),
    ]);
    return { dictionaries, editorReferences };
  });
  const applicableTypes = references.dictionaries.filter(
    (item) =>
      item.kind === "type" && item.applicableCategories.includes("attraction"),
  );
  const typeOption =
    applicableTypes.find((item) => item.id === preferredTypeId) ??
    applicableTypes[0];
  expect(
    typeOption,
    "Missing attraction-applicable seeded POI type",
  ).toBeDefined();
  expect(
    references.editorReferences.some(
      (item) => item.kind === "city" && item.id === cityId,
    ),
    `Seeded city ${cityId} is not eligible for POI editing`,
  ).toBe(true);
  const mediaOption = references.editorReferences.find(
    (item) => item.kind === "media_asset",
  );
  expect(mediaOption, "Missing publishable seeded media asset").toBeDefined();
  await page.getByRole("button", { name: "新建 POI" }).click();
  await expect(page.getByRole("heading", { name: "POI 编辑器" })).toBeVisible();

  await page.getByRole("button", { name: "多语言内容" }).click();
  await page.getByRole("tab", { name: "English" }).click();
  await page.getByRole("textbox", { name: "名称" }).fill("Codex Smoke POI");
  await page.getByRole("button", { name: "基础信息" }).click();
  await page.getByRole("combobox", { name: "景点子类型" }).click();
  await page
    .getByRole("option", { exact: true, name: typeOption!.name })
    .click();
  await page.getByRole("button", { name: "保存草稿" }).click();
  await expect(page).toHaveURL(/\/admin\/pois\/[0-9a-f-]{36}$/);

  await page.getByRole("button", { name: "发布" }).click();
  await page.getByRole("button", { name: "确认发布" }).click();
  await expect(
    page.getByRole("alert").filter({ hasText: "请修正以下字段" }),
  ).toBeVisible();

  await page.getByRole("button", { name: "多语言内容" }).click();
  const locales = [
    "English",
    "简体中文",
    "繁體中文",
    "日本語",
    "한국어",
    "Tiếng Việt",
    "ไทย",
    "Bahasa Melayu",
    "Français",
    "Italiano",
    "Bahasa Indonesia",
    "Русский",
    "Português",
  ];
  for (const [index, locale] of locales.entries()) {
    await page.getByRole("tab", { name: locale, exact: true }).click();
    const panel = page.getByRole("tabpanel", { name: locale, exact: true });
    await panel
      .getByRole("textbox", { name: "名称" })
      .fill(`Smoke POI ${index}`);
    await panel
      .getByRole("textbox", { name: "详细描述" })
      .fill("Smoke description");
    await panel.getByRole("textbox", { name: "地址" }).fill("Smoke address");
    await panel
      .getByRole("textbox", { name: "SEO 标题" })
      .fill("Smoke SEO title");
    await panel
      .getByRole("textbox", { name: "SEO 描述" })
      .fill("Smoke SEO description");
  }
  await page.getByRole("button", { name: "基础信息" }).click();
  await page.getByRole("textbox", { name: "纬度" }).fill("22.5431");
  await page.getByRole("textbox", { name: "经度" }).fill("114.0579");

  await page.getByRole("button", { name: "媒体" }).click();
  await page.getByRole("combobox", { name: "已有媒体资源" }).click();
  await page
    .getByRole("option", { exact: true, name: mediaOption!.name })
    .click();
  await page.getByRole("button", { name: "关联已有媒体" }).click();
  for (const [index, locale] of locales.entries()) {
    await page.getByRole("combobox", { name: "替代文本语言" }).click();
    await page.getByRole("option", { exact: true, name: locale }).click();
    await page
      .getByRole("textbox", { name: `${locale}替代文本` })
      .fill(`Smoke cover alt ${index}`);
  }
  await page.getByRole("button", { name: "保存草稿" }).click();
  await expect(page.getByText(/所有更改已保存/)).toBeVisible();
  await page.getByRole("button", { name: "发布" }).click();
  await page.getByRole("button", { name: "确认发布" }).click();
  await expect(page.getByRole("button", { name: "下线" })).toBeVisible();
  await page.getByRole("button", { name: "下线" }).click();
  await page.getByRole("button", { name: "确认下线" }).click();
  await expect(page.getByRole("button", { name: "发布" })).toBeVisible();
  await page.reload();
  await expect(page.getByRole("heading", { name: "POI 编辑器" })).toBeVisible();
  await page.getByRole("button", { name: "状态日志" }).click();
  await expect(page.getByRole("heading", { name: "状态日志" })).toBeVisible();
  await expect(
    page
      .locator("ol > li")
      .filter({ hasText: /已上线 → 已下线 · 版本 \d+ → \d+/ }),
  ).toHaveCount(1);
});
