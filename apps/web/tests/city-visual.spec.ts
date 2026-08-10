import { expect, test } from "@playwright/test";

test("Web city surface", async ({ page }) => {
  await page.goto("http://127.0.0.1:3000/zh-CN/cities");
  await expect(
    page.getByRole("heading", { name: "从一座城市开始认识中国" }),
  ).toBeVisible();
  await expect(page).toHaveScreenshot("web-cities-default.png", {
    fullPage: true,
  });
});
