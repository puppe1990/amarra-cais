import { test, expect } from "@playwright/test";

test("eager and lazy frames fetch only when their content is needed", async ({ page }) => {
  const requests = [];
  await page.route("**/frame-content/*", (route) => {
    const name = new URL(route.request().url()).pathname.split("/").at(-1);
    requests.push(name);
    return route.fulfill({ contentType: "text/html", body: `<p>${name}</p>` });
  });
  await page.route("**/frame-test", (route) =>
    route.fulfill({
      contentType: "text/html",
      body: `<!doctype html>
<main id="amarra-main">
  <amarra-frame id="eager" src="/frame-content/eager"></amarra-frame>
  <div style="height: 200vh"></div>
  <amarra-frame id="lazy" src="/frame-content/initial" loading="lazy" style="display:block; min-height:1px"></amarra-frame>
</main>
<script src="/static/js/amarra.js"></script>`,
    })
  );

  await page.goto("/frame-test");
  await expect(page.locator("#eager p")).toHaveText("eager");
  const lazy = page.locator("#lazy");
  await lazy.evaluate((el) => el.setAttribute("src", "/frame-content/replaced"));
  expect(requests).toEqual(["eager"]);
  await lazy.scrollIntoViewIfNeeded();
  await expect(lazy.locator("p")).toHaveText("replaced");
  await lazy.evaluate((el) => el.setAttribute("src", "/frame-content/next"));
  await expect(lazy.locator("p")).toHaveText("next");
  expect(requests).toEqual(["eager", "replaced", "next"]);
});
