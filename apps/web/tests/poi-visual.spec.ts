import { expect, test, type Page } from "@playwright/test";

const webBaseURL = "http://127.0.0.1:3000";
const fixtureBaseURL = "http://127.0.0.1:18082";

test.beforeEach(async ({ request }) => {
  const response = await request.post(`${fixtureBaseURL}/__test/reset`);
  expect(response.ok()).toBe(true);
});

test("Web POI list matches the approved public-site composition", async ({
  page,
}) => {
  await page.goto(`${webBaseURL}/zh-CN/pois`);
  await settleVisualPage(page);

  await expect(page.getByRole("banner")).toBeVisible();
  await expect(page.getByRole("article")).toHaveCount(6);
  await expect(page.getByRole("combobox", { name: "全部地点" })).toBeVisible();
  await assertNoHorizontalOverflow(page);
  await removeNextDevTools(page);

  await expect(page).toHaveScreenshot("web-pois-list.png", {
    animations: "disabled",
  });
});

test("Web POI detail matches the approved gallery and panel composition", async ({
  page,
}) => {
  await page.goto(`${webBaseURL}/zh-CN/pois`);
  const firstDetail = page.locator("article").first().getByRole("link");
  await expect(firstDetail).toBeVisible();
  await firstDetail.click();
  await settleVisualPage(page);

  const gallery = renderedGallery(page);
  await expect(gallery).toBeVisible();
  await expect(gallery.locator("img")).toHaveCount(5);
  await settleVisualPage(page);
  await expect(page.getByRole("link", { name: "返回地点列表" })).toBeVisible();
  await assertNoHorizontalOverflow(page);
  await removeNextDevTools(page);

  await expect(page).toHaveScreenshot("web-pois-detail.png", {
    animations: "disabled",
  });
});

test("POI navigation and detail remain operable without overflow at 1024px", async ({
  page,
}) => {
  await page.emulateMedia({ reducedMotion: "no-preference" });
  await page.setViewportSize({ width: 1024, height: 900 });
  await page.goto(`${webBaseURL}/zh-CN/pois?limit=3`);
  await settleVisualPage(page);

  await expect(page.getByRole("navigation", { name: "主导航" })).toBeVisible();
  await expect(page.getByRole("combobox", { name: "全部地点" })).toBeVisible();
  const nextLink = page.getByRole("link", { name: "下一页" });
  await expect(nextLink).toBeVisible();
  await assertNoHorizontalOverflow(page);

  await nextLink.click();
  await expect(page).toHaveURL(/\/zh-CN\/pois\?.*cursor=/);
  await expect(page.getByRole("article")).toHaveCount(3);
  await assertNoHorizontalOverflow(page);

  const primaryNavigation = page.getByRole("navigation", { name: "主导航" });
  await primaryNavigation.getByRole("link", { name: "景点" }).click();
  await expect(page).toHaveURL(`${webBaseURL}/zh-CN/pois`);

  const categorySelector = page.getByRole("combobox", { name: "全部地点" });
  await categorySelector.selectOption("attraction");
  await page.getByRole("button", { name: "全部地点" }).click();
  await expect(page).toHaveURL(/\/zh-CN\/pois\?.*category=attraction/);
  await expect(page.getByRole("article")).toHaveCount(1);

  const card = page.locator("article").first();
  const detailLink = card.getByRole("link");
  const detailHref = await detailLink.getAttribute("href");
  expect(detailHref).toMatch(
    /^\/zh-CN\/pois\/.+-90000000-0000-5000-8000-000000000001$/,
  );
  await expect(detailLink).toBeVisible();
  const restingCard = await card.evaluate(cardVisualState);
  await card.hover();
  await expect(card).toBeVisible();
  expect(await card.evaluate((element) => element.matches(":hover"))).toBe(
    true,
  );
  const hoveredCard = await card.evaluate(cardVisualState);
  expect(hoveredCard).not.toEqual(restingCard);

  await detailLink.focus();
  await page.keyboard.press("Shift+Tab");
  await page.keyboard.press("Tab");
  await expect(detailLink).toBeFocused();
  expect(
    await detailLink.evaluate((element) => getComputedStyle(element).boxShadow),
  ).not.toBe("none");
  await page.keyboard.press("Enter");
  await expect(page).toHaveURL(new URL(detailHref!, webBaseURL).toString());
  await settleVisualPage(page);
  const gallery = renderedGallery(page);
  const backLink = page.getByRole("link", { name: "返回地点列表" });
  await expect(gallery).toBeVisible();
  await expect(gallery.locator("img")).toHaveCount(5);
  await settleVisualPage(page);
  await expect(backLink).toBeVisible();
  await assertNoHorizontalOverflow(page);

  await backLink.click();
  await expect(page).toHaveURL(`${webBaseURL}/zh-CN/pois`);
});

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
    await Promise.all(
      Array.from(document.images, (image) =>
        image.complete
          ? Promise.resolve()
          : image.decode().catch(() => undefined),
      ),
    );
  });
  await removeNextDevTools(page);
}

async function removeNextDevTools(page: Page) {
  await page.evaluate(() => {
    document
      .querySelectorAll("nextjs-portal")
      .forEach((portal) => portal.remove());
  });
  await expect(page.locator("nextjs-portal")).toHaveCount(0);
}

async function assertNoHorizontalOverflow(page: Page) {
  const dimensions = await page.evaluate(() => ({
    clientWidth: document.documentElement.clientWidth,
    scrollWidth: document.documentElement.scrollWidth,
  }));
  expect(dimensions.scrollWidth).toBeLessThanOrEqual(dimensions.clientWidth);
}

function renderedGallery(page: Page) {
  return page.locator('section[aria-label="图片集"]:not([role="status"])');
}

function cardVisualState(element: Element) {
  const image = element.querySelector("img");
  const style = getComputedStyle(element);
  return {
    boxShadow: style.boxShadow,
    imageTransform: image ? getComputedStyle(image).transform : "none",
    transform: style.transform,
  };
}
