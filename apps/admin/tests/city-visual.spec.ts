import { expect, test } from "@playwright/test";

test("Admin compact city surface and dialog", async ({ page }) => {
  await page.goto("http://127.0.0.1:3001/admin/cities");
  await expect(page.locator('[data-density="compact"]')).toBeVisible();
  await expect(page).toHaveScreenshot("admin-cities-compact.png", {
    fullPage: true,
  });

  await page.getByRole("button", { name: "编辑 北京" }).click();
  const dialog = page.getByRole("dialog", { name: "编辑城市" });
  await expect(dialog).toBeVisible();
  await expect(dialog).toHaveScreenshot("admin-city-dialog.png");
});
