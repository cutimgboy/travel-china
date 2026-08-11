import { expect, test } from "@playwright/test";

const testSession = process.env.TRAVEL_CHINA_ADMIN_TEST_SESSION;
const cityId = process.env.TRAVEL_CHINA_POI_SMOKE_CITY_ID;
const typeId = process.env.TRAVEL_CHINA_POI_SMOKE_TYPE_ID;
const identityReady =
  testSession !== undefined && cityId !== undefined && typeId !== undefined;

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
  const dictionaryPage = await page.evaluate(async () => {
    const response = await fetch(
      "/api/admin/v1/poi-dictionaries?locale=zh&limit=100",
    );
    if (!response.ok) throw new Error("Failed to load POI dictionaries");
    return (await response.json()) as {
      items: Array<{ id: string; name: string }>;
    };
  });
  const typeOption = dictionaryPage.items.find((item) => item.id === typeId);
  expect(typeOption, `Missing seeded POI type ${typeId}`).toBeDefined();
  await page.getByRole("button", { name: "新建 POI" }).click();
  await expect(page.getByRole("heading", { name: "POI 编辑器" })).toBeVisible();

  await page.getByRole("button", { name: "多语言内容" }).click();
  await page.getByRole("tab", { name: "English" }).click();
  await page.getByRole("textbox", { name: "名称" }).fill("Codex Smoke POI");
  await page.getByRole("button", { name: "基础信息" }).click();
  await page.getByRole("combobox", { name: "POI 类型" }).click();
  await page
    .getByRole("option", { exact: true, name: typeOption!.name })
    .click();
  await page.getByRole("button", { name: "保存草稿" }).click();
  await expect(page).toHaveURL(/\/admin\/pois\/[0-9a-f-]{36}$/);

  await page.getByRole("button", { name: "发布" }).click();
  await page.getByRole("button", { name: "确认发布" }).click();
  await expect(page.getByRole("alert")).toContainText("请修正以下字段");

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
  await page.getByRole("button", { name: "保存草稿" }).click();
  await expect(page.getByText(/所有更改已保存/)).toBeVisible();
  await page.getByRole("button", { name: "发布" }).click();
  await page.getByRole("button", { name: "确认发布" }).click();
  await expect(page.getByRole("button", { name: "下线" })).toBeVisible();
  await page.getByRole("button", { name: "下线" }).click();
  await page.getByRole("button", { name: "确认下线" }).click();
  await expect(page.getByRole("button", { name: "发布" })).toBeVisible();
  await page.getByRole("button", { name: "状态日志" }).click();
  await expect(page.getByRole("heading", { name: "状态日志" })).toBeVisible();
  await expect(page.getByText(/已下线/)).toBeVisible();
});
