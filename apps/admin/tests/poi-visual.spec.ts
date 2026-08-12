import { expect, test, type Page } from "@playwright/test";

const poiId = "90000000-0000-5000-8000-000000000001";
const cityId = "60000000-0000-5000-8000-000000000001";

const listResponse = {
  items: [
    {
      category: "attraction",
      cityId,
      createdAt: "2026-08-11T08:00:00Z",
      id: poiId,
      objectKind: "poi",
      sortOrder: 10,
      status: "draft",
      translation: { locale: "zh", name: "故宫博物院" },
      updatedAt: "2026-08-11T09:30:00Z",
      version: 3,
    },
    {
      category: "restaurant",
      cityId,
      createdAt: "2026-08-10T08:00:00Z",
      id: "90000000-0000-5000-8000-000000000002",
      objectKind: "poi",
      sortOrder: 20,
      status: "online",
      translation: { locale: "zh", name: "四季民福" },
      updatedAt: "2026-08-10T16:20:00Z",
      version: 8,
    },
  ],
  limit: 20,
  nextCursor: "visual-next-page",
  overview: {
    all: 42,
    draft: 9,
    offline: 4,
    online: 25,
    translationMissing: 4,
  },
  total: 42,
};

const detailResponse = {
  category: "attraction",
  categoryDetails: {
    category: "attraction",
    recommendedDurationMinutes: 180,
    typeId: "10000000-0000-5000-8000-000000000001",
  },
  cityId,
  createdAt: "2026-08-11T08:00:00Z",
  facilityIds: ["50000000-0000-5000-8000-000000000001"],
  id: poiId,
  location: { latitude: 39.9163, longitude: 116.3972 },
  media: [],
  objectKind: "poi",
  openingPeriods: [
    {
      closesAt: "17:00",
      crossesMidnight: false,
      opensAt: "08:30",
      weekday: 1,
    },
  ],
  phone: "+86 10 8500 7421",
  referencePrice: { amount: "60.00", currency: "CNY" },
  sortOrder: 10,
  status: "draft",
  translation: { locale: "zh", name: "故宫博物院" },
  translations: [
    {
      address: "北京市东城区景山前街 4 号",
      description: "穿行于中轴线宫殿群，阅读明清两代皇家建筑与馆藏。",
      locale: "zh",
      name: "故宫博物院",
      seoDescription: "故宫博物院开放时间、门票与参观路线。",
      seoTitle: "故宫博物院参观指南",
      summary: "中国明清两代皇家宫殿。",
    },
    {
      address: "4 Jingshan Front Street, Beijing",
      description:
        "Walk through the central palace axis and discover imperial architecture and collections.",
      locale: "en",
      name: "The Palace Museum",
      seoDescription:
        "Opening hours, tickets and routes for the Palace Museum.",
      seoTitle: "Palace Museum visitor guide",
      summary: "The imperial palace of the Ming and Qing dynasties.",
    },
  ],
  updatedAt: "2026-08-11T09:30:00Z",
  version: 3,
};

async function interceptPoiApi(page: Page) {
  await page.route("**/api/admin/v1/**", async (route) => {
    const request = route.request();
    const url = new URL(request.url());
    if (request.method() === "GET" && url.pathname === "/api/admin/v1/pois") {
      await route.fulfill({ json: listResponse });
      return;
    }
    if (
      request.method() === "GET" &&
      url.pathname === `/api/admin/v1/pois/${poiId}`
    ) {
      await route.fulfill({ json: detailResponse });
      return;
    }
    if (
      request.method() === "GET" &&
      url.pathname === "/api/admin/v1/poi-dictionaries"
    ) {
      await route.fulfill({
        json: {
          items: [
            {
              active: true,
              code: "palace",
              id: "10000000-0000-5000-8000-000000000001",
              kind: "type",
              name: "宫殿",
              applicableCategories: ["attraction"],
            },
            {
              active: true,
              code: "accessible",
              id: "50000000-0000-5000-8000-000000000001",
              kind: "facility",
              name: "无障碍设施",
              applicableCategories: [
                "attraction",
                "restaurant",
                "museum",
                "shopping",
                "experience",
                "embassy",
              ],
            },
          ],
          limit: 100,
        },
      });
      return;
    }
    if (
      request.method() === "GET" &&
      url.pathname === "/api/admin/v1/poi-editor-references"
    ) {
      await route.fulfill({
        json: {
          items: [
            { id: cityId, kind: "city", name: "北京" },
            {
              id: "70000000-0000-5000-8000-000000000001",
              kind: "media_asset",
              name: "故宫博物院封面图",
            },
          ],
          limit: 100,
        },
      });
      return;
    }
    if (
      request.method() === "GET" &&
      url.pathname === `/api/admin/v1/pois/${poiId}/status-log`
    ) {
      await route.fulfill({
        json: {
          items: [
            {
              action: "updated",
              actorName: "运营员甲",
              afterStatus: "draft",
              afterVersion: 3,
              beforeStatus: "draft",
              beforeVersion: 2,
              id: "80000000-0000-5000-8000-000000000001",
              occurredAt: "2026-08-11T09:30:00Z",
              poiId,
              requestId: "req-visual-update",
            },
          ],
          limit: 100,
        },
      });
      return;
    }
    await route.fulfill({
      json: {
        code: "UNEXPECTED_VISUAL_REQUEST",
        fieldErrors: [],
        messageKey: "errors.visual",
        requestId: "req-visual-unexpected",
        retryable: false,
      },
      status: 500,
    });
  });
}

async function expectShellAnchors(page: Page) {
  const header = await page.locator("header").first().boundingBox();
  const sidebar = await page.locator("aside").first().boundingBox();
  expect(header?.height).toBe(56);
  expect(sidebar?.width).toBe(224);
}

async function settleVisualPage(page: Page) {
  await page.addStyleTag({
    content: `
      *, *::before, *::after {
        animation-duration: 0s !important;
        animation-delay: 0s !important;
        transition-duration: 0s !important;
        caret-color: transparent !important;
      }

      nextjs-portal {
        display: none !important;
      }
    `,
  });
  await page.evaluate(async () => {
    await document.fonts.ready;
    document
      .querySelectorAll("nextjs-portal")
      .forEach((portal) => portal.remove());
  });
  await expect(page.locator("nextjs-portal")).toHaveCount(0);
}

test.beforeEach(async ({ page }) => {
  await interceptPoiApi(page);
});

test("Admin POI list baseline", async ({ page }) => {
  await page.goto("http://127.0.0.1:3001/admin/pois");
  await expect(
    page.getByRole("heading", { name: "POI 数据中心" }),
  ).toBeVisible();
  await expect(page.getByRole("table", { name: "POI 列表" })).toBeVisible();
  await expectShellAnchors(page);
  await settleVisualPage(page);
  await expect(page).toHaveScreenshot("admin-poi-list.png");
});

test("Admin POI editor basic and translated preview baselines", async ({
  page,
}) => {
  await page.goto(`http://127.0.0.1:3001/admin/pois/${poiId}`);
  await expect(page.getByRole("heading", { name: "POI 编辑器" })).toBeVisible();
  await expectShellAnchors(page);

  const configuration = await page
    .getByRole("navigation", { name: "POI 配置" })
    .locator("..")
    .locator("..")
    .boundingBox();
  const preview = await page
    .getByRole("complementary", { name: "草稿预览" })
    .boundingBox();
  expect(configuration?.width).toBe(224);
  expect(preview?.width).toBe(384);
  await settleVisualPage(page);
  await expect(page).toHaveScreenshot("admin-poi-editor-basic.png");

  await page.getByRole("button", { name: "多语言内容" }).click();
  await expect(page.getByRole("tab", { name: "English" })).toBeVisible();
  await settleVisualPage(page);
  await expect(page).toHaveScreenshot(
    "admin-poi-editor-translations-preview.png",
  );
});
