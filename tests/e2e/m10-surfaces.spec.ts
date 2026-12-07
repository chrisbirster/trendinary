import { expect, test } from "@playwright/test";

// All chart responses are intercepted fixtures, never production observations.
for (const surface of [
  { path: "/", api: "**/api/v1/trends", empty: "No trends are currently charted." },
  { path: "/peep", api: "**/api/v1/peep?*", empty: "No current trend has crossed the PEEP early-signal gate. Quiet is valid output." },
  { path: "/fomo", api: "**/api/v1/fomo?*", empty: "Nothing strong enough to make the briefing yet." },
]) {
  test(surface.path + " distinguishes successful empty from unavailable", async ({ page }) => {
    await page.route(surface.api, route => route.fulfill({status:200,contentType:"application/json",body:JSON.stringify({data:[]})}));
    await page.goto(surface.path);
    await expect(page.getByText(surface.empty,{exact:true})).toBeVisible();
    await page.unroute(surface.api);
    await page.route(surface.api, route => route.fulfill({status:503,contentType:"application/json",body:"{}"}));
    await page.reload();
    await expect(page.getByText("Trendinary API 503",{exact:true})).toBeVisible();
    await expect(page.getByText(surface.empty,{exact:true})).toHaveCount(0);
  });
}
test("Following failed initialization does not claim a quiet radar", async ({ page }) => {
  await page.route("**/api/v1/**", route => route.fulfill({status:503,contentType:"application/json",body:"{}"}));
  await page.goto("/following");
  await expect(page.getByText("UNAVAILABLE",{exact:true})).toBeVisible();
  await expect(page.getByText("Nothing material changed.",{exact:true})).toHaveCount(0);
  await expect(page.getByText("Alert inbox unavailable or loading.",{exact:true})).toBeVisible();
});
