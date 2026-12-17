import { test, expect } from "@playwright/test";

function distCard(page) {
  return page
    .locator(".cais-select-search")
    .filter({ has: page.locator("select[name=distribuidora]") });
}

test("select hook searches and writes the choice back to the native select", async ({ page }) => {
  await page.goto("/picker");
  const native = page.locator("select[name=distribuidora]");
  const trigger = distCard(page).locator(".cais-select-search-trigger");
  await expect(trigger).toBeVisible();

  await trigger.click();
  const search = distCard(page).locator(".cais-select-search-input");
  await search.fill("ene");

  const rows = distCard(page).locator(".cais-select-search-option:not(.is-hidden)");
  await expect(rows).toHaveCount(1);
  await rows.first().click();

  await expect(native).toHaveValue("enel");
  await expect(trigger).toContainText("Enel");
  await expect(distCard(page).locator(".cais-select-search-panel")).toBeHidden();
});

// #327: a dependent select fills its options after mount; the listbox must
// rebuild instead of freezing on the first snapshot.
test("select hook rebuilds the list when the native options change", async ({ page }) => {
  await page.goto("/picker");
  await page.evaluate(() => {
    const select = document.querySelector("select[name=distribuidora]");
    const option = document.createElement("option");
    option.value = "neoenergia";
    option.textContent = "Neoenergia";
    select.add(option);
  });

  await distCard(page).locator(".cais-select-search-trigger").click();
  await distCard(page).locator(".cais-select-search-input").fill("neo");
  const rows = distCard(page).locator(".cais-select-search-option:not(.is-hidden)");
  await expect(rows).toHaveCount(1);
  await expect(rows.first()).toContainText("Neoenergia");
});

// #414: .amarra-field w-full on an absolutely positioned native <select>
// sibling stretched scrollWidth. Nesting + utilities clip must keep the page
// from growing at desktop and phone widths.
test("select hook does not stretch the page at 1440 or 390", async ({ page }) => {
  for (const width of [1440, 390]) {
    await page.setViewportSize({ width, height: 900 });
    await page.goto("/picker");
    await expect(distCard(page).locator(".cais-select-search-trigger")).toBeVisible();
    const box = await page.evaluate(() => ({
      scrollWidth: document.documentElement.scrollWidth,
      clientWidth: document.documentElement.clientWidth,
    }));
    expect(box.scrollWidth, `viewport ${width}`).toBe(box.clientWidth);
  }
});
