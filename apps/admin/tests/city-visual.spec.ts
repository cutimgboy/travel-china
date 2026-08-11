import { expect, test } from "@playwright/test";

test("Admin compact city surface and dialog", async ({ page }) => {
  await page.goto("http://127.0.0.1:3001/admin/cities");
  await expect(page.locator('[data-density="compact"]')).toBeVisible();
  const statusFilter = page.getByRole("combobox", { name: "状态筛选" });
  await expect(statusFilter).toContainText("全部状态");
  const heading = page.getByRole("heading", { name: "城市管理" });
  const styleTokens = await page.evaluate(() => {
    const probe = document.createElement("span");
    document.body.append(probe);
    probe.style.color = "var(--color-text-primary)";
    const primary = getComputedStyle(probe).color;
    probe.style.borderRadius = "var(--radius-container)";
    const containerRadius = getComputedStyle(probe).borderRadius;
    probe.remove();
    return { containerRadius, primary };
  });
  await expect(heading).toHaveCSS("color", styleTokens.primary);

  await statusFilter.click();
  const listbox = page.getByRole("listbox");
  await expect(listbox).toBeVisible();
  await expect(listbox).toHaveCSS("border-radius", styleTokens.containerRadius);
  await page.keyboard.press("Escape");

  await expect(page).toHaveScreenshot("admin-cities-compact.png", {
    fullPage: true,
  });

  await page.getByRole("button", { name: "编辑 北京" }).click();
  const dialog = page.getByRole("dialog", { name: "编辑城市" });
  await expect(dialog).toBeVisible();
  await expect(dialog).toHaveCSS("border-radius", styleTokens.containerRadius);
  await expect(dialog).toHaveScreenshot("admin-city-dialog.png");
});
