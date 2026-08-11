import { expect, test } from "@playwright/test";

const webBaseURL = "http://127.0.0.1:3000";
const publicAPIBaseURL = "http://127.0.0.1:18080";
const fixtureBaseURL = "http://127.0.0.1:18082";

test.describe.serial("real Go Web POI publication smoke", () => {
  test.beforeEach(async ({ request }) => {
    const response = await request.post(`${fixtureBaseURL}/__test/reset`);
    expect(response.ok()).toBe(true);
  });

  test("published content browses canonically and disappears from direct public reads after offline", async ({
    page,
    request,
  }) => {
    const initialList = await request.get(
      `${publicAPIBaseURL}/api/v1/pois?locale=zh&limit=20`,
    );
    expect(initialList.status()).toBe(200);
    const initialPayload = (await initialList.json()) as PublicPOIList;
    expect(initialPayload.items).toHaveLength(6);
    const first = initialPayload.items[0]!;
    const initialDetail = await request.get(
      `${publicAPIBaseURL}/api/v1/pois/${first.id}?locale=zh`,
    );
    expect(initialDetail.status(), await initialDetail.text()).toBe(200);

    await page.goto(`${webBaseURL}/zh-CN/pois`);
    const firstDetail = page.locator("article").first().getByRole("link");
    await expect(firstDetail).toContainText(first.name);
    const canonicalPath = await firstDetail.getAttribute("href");
    expect(canonicalPath).toBeTruthy();
    await firstDetail.click();
    await expect(page).toHaveURL(
      new URL(canonicalPath!, webBaseURL).toString(),
    );
    await expect(page.getByRole("heading", { name: first.name })).toBeVisible({
      timeout: 30_000,
    });

    await page.goto(`${webBaseURL}/zh-CN/pois/stale-${first.id}`);
    await expect(page).toHaveURL(
      new URL(canonicalPath!, webBaseURL).toString(),
      {
        timeout: 30_000,
      },
    );

    const offline = await request.post(
      `${fixtureBaseURL}/__test/offline/${first.id}`,
    );
    expect(offline.status()).toBe(200);

    const listAfterOffline = await request.get(
      `${publicAPIBaseURL}/api/v1/pois?locale=zh&limit=20`,
    );
    expect(listAfterOffline.status()).toBe(200);
    const listAfterOfflinePayload =
      (await listAfterOffline.json()) as PublicPOIList;
    expect(listAfterOfflinePayload.items.map((item) => item.id)).not.toContain(
      first.id,
    );

    const detailAfterOffline = await request.get(
      `${publicAPIBaseURL}/api/v1/pois/${first.id}?locale=zh`,
    );
    expect(detailAfterOffline.status()).toBe(404);
  });
});

interface PublicPOIList {
  items: Array<{ id: string; name: string }>;
}
