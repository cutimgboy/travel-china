import { expect, test } from "@playwright/test";

test("Web city surface", async ({ page }) => {
  await page.goto("http://127.0.0.1:3000/zh-CN/cities");
  const heading = page.getByRole("heading", {
    name: "从一座城市开始认识中国",
  });
  const introduction = page.getByText(
    "以城市为线索，慢慢走进风景、日常与地方风味。",
  );
  await expect(heading).toBeVisible();
  const textColors = await page.evaluate(() => {
    const probe = document.createElement("span");
    document.body.append(probe);
    probe.style.color = "var(--color-text-primary)";
    const primary = getComputedStyle(probe).color;
    probe.style.color = "var(--color-text-secondary)";
    const secondary = getComputedStyle(probe).color;
    probe.remove();
    return { primary, secondary };
  });
  await expect(heading).toHaveCSS("color", textColors.primary);
  await expect(introduction).toHaveCSS("color", textColors.secondary);
  expect(textColors.primary).not.toBe(textColors.secondary);
  await expect(page).toHaveScreenshot("web-cities-default.png", {
    fullPage: true,
  });

  const beijingCta = page.getByRole("link", { name: "探索北京" });
  await expect(beijingCta).toHaveAttribute("data-slot", "button");
  await beijingCta.click();
  await expect(page).toHaveURL("http://127.0.0.1:3000/zh-CN/cities/beijing");
});
