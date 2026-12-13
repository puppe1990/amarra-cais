import { test, expect } from "@playwright/test";

test("dialog hook opens a native dialog, Esc closes, focus returns", async ({ page }) => {
  await page.goto("/dialog");
  const opener = page.getByRole("button", { name: "Open dialog" });
  await opener.click();
  const dialog = page.locator("dialog");
  await expect(dialog).toBeVisible();
  await expect(dialog).toHaveJSProperty("open", true);

  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();
  await expect(opener).toBeFocused();
});

// #410: a 422 re-renders <dialog open>; without promotion it has no backdrop
// and no focus trap (the browser only sees the attribute).
test("server-rendered <dialog open> is promoted to modal on load", async ({ page }) => {
  await page.goto("/dialogopen");
  const dialog = page.locator("#server-modal");
  await expect(dialog).toBeVisible();
  expect(await dialog.evaluate((el) => el.matches(":modal"))).toBe(true);

  await page.keyboard.press("Escape");
  await expect(dialog).toBeHidden();

  const opener = page.getByRole("button", { name: "Open server dialog" });
  await opener.click();
  await expect(dialog).toBeVisible();
  expect(await dialog.evaluate((el) => el.matches(":modal"))).toBe(true);
});

// #411: the Drive morph after the save keeps the same <dialog> and drops
// `open`. Chromium leaves the node in the top layer with .open false, which
// used to freeze clicks behind an invisible ::backdrop. A GET form here walks
// the same visit/morph path as the 303 after a POST.
test("morph releasing open frees the top layer and the opener works again", async ({ page }) => {
  await page.goto("/dialog");
  const opener = page.getByRole("button", { name: "Open dialog" });
  await opener.click();
  const dialog = page.locator("#e2e-dialog");
  await expect(dialog).toBeVisible();

  // Proves Idiomorph morphed this node instead of replacing it.
  await page.evaluate(() => {
    document.querySelector("#e2e-dialog").__preMorph = true;
  });

  await page.getByRole("button", { name: "Reload page" }).click();
  await expect(dialog).toBeHidden();
  expect(await dialog.evaluate((el) => el.__preMorph === true)).toBe(true);
  expect(await dialog.evaluate((el) => el.matches(":modal"))).toBe(false);

  // A leftover ::backdrop would swallow this click.
  await opener.click();
  await expect(dialog).toBeVisible();
  expect(await dialog.evaluate((el) => el.matches(":modal"))).toBe(true);
});
