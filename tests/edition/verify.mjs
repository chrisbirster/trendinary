// Run from the baseline repository root. Compile only the unmounted component.
// All documents and scripts are fulfilled in memory, even the preview control.
import assert from "node:assert/strict";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { build } from "vite";
import { chromium, expect } from "@playwright/test";

if (!process.argv[2]) throw Error("Supply a pinned checkout of v2/edition-fixtures.mjs");
const { scenarios, billboardPage, inline } = await import(pathToFileURL(resolve(process.argv[2])).href);
const views = scenarios();
const control = billboardPage();
const bundle = await build({
  publicDir: false,
  build: {
    write: false, emptyOutDir: false, cssCodeSplit: false,
    rolldownOptions: { input: resolve("tests/edition/reader.tsx") },
  },
});
const output = [bundle].flat().flatMap((item) => item.output);
const entry = output.find(item => item.type === "chunk" && item.isEntry);
assert.ok(entry, "missing test entry");
const css = output.filter(item => item.fileName.endsWith(".css"));
assert.ok(css.length, "missing stylesheet");
const origin = "http://127.0.0.1:4189";
const errors = [];
const browser = await chromium.launch();
try {
  const context = await browser.newContext({ serviceWorkers: "block", viewport: { width: 390, height: 844 } });
  context.on("page", page => page.on("pageerror", e => errors.push(e.message)));
  await context.route("**/*", route => {
    const url = new URL(route.request().url());
    if (url.origin === origin && route.request().method() === "GET") {
      const page = body => route.fulfill({ contentType: "text/html; charset=utf-8", body });
      if (url.pathname === "/reference") return page(control);
      if (url.pathname === "/solid") {
        const label = url.searchParams.get("view");
        assert.ok(Object.hasOwn(views, label));
        const { comparison, ...view } = views[label];
        return page([
          '<!doctype html><html lang="en"><meta charset="utf-8"><title>Offline edition</title>',
          ...css.map(item => '<link rel="stylesheet" href="/' + item.fileName + '">'),
          '<body><div id="root"></div><script type="application/json" id="fixture">',
          inline(view), '</script><script type="module" src="/' + entry.fileName + '"></script></body></html>',
        ].join(""));
      }
      if (url.pathname === "/favicon.ico") return route.fulfill({ status: 204 });
      const asset = output.find(item => "/" + item.fileName === url.pathname);
      if (asset?.type === "chunk") return route.fulfill({ contentType: "text/javascript", body: asset.code });
      if (css.includes(asset)) return route.fulfill({ contentType: "text/css", body: asset.source });
    }
    errors.push("Unexpected browser request " + url.pathname);
    return route.abort();
  });

  const reference = await context.newPage();
  const solid = await context.newPage();
  await reference.goto(origin + "/reference#reader");
  const rows = solid.locator("article");
  const controls = reference.locator("#edition-cards section");
  const select = async label => {
    await solid.goto(origin + "/solid?view=" + encodeURIComponent(label));
    await expect(solid.getByRole("heading", { level: 1 })).toHaveText("What changed?");
  };
  let comparisons = 0;
  for (const [label, view] of Object.entries(views)) {
    await reference.locator("#rehearsal").selectOption({ label });
    await select(label);
    const status = (await reference.locator("#edition-state").textContent()).split(" · ")[0];
    await expect(solid.locator('[role="status"]')).toContainText(status);
    await expect(rows).toHaveCount(view.cards.length);
    assert.deepEqual(await rows.locator("h2").allTextContents(), await controls.locator("h2").allTextContents());
    assert.deepEqual(await rows.locator("[data-movement]").allTextContents(), await controls.locator(".counts").allTextContents());
    assert.deepEqual(await rows.locator("[data-reason]").allTextContents(), view.cards.map(t => t.reason));
    assert.deepEqual(await rows.evaluateAll(list => list.map(el => el.dataset.topic)), view.cards.map(t => t.id));
    assert.deepEqual(await rows.locator("[data-source]").evaluateAll(list => list.map(el => el.dataset.source)), view.cards.map(t => t.sourceID));
    if (view.cutoff) {
      const cutoff = new Date(view.cutoff).toISOString().slice(0, 16).replace("T", " ") + " UTC";
      await expect(solid.getByText("Evidence through " + cutoff, { exact: false })).toBeVisible();
    }
    assert.ok(await solid.evaluate(() => document.documentElement.scrollWidth <= innerWidth), label);
    comparisons++;
  }
  await select("Twenty topics");
  const search = solid.getByRole("searchbox", { name: "Find a topic" });
  await search.fill("pocket kites");
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("#20");
  await expect(rows).toContainText("Change unknown");
  await rows.locator("summary").press("Enter");
  await expect(rows.locator("[data-source]")).toBeVisible();
  await expect(rows.locator("[data-source]")).toContainText("Toy shop folding guide");
  await search.fill("missing example");
  await expect(rows).toHaveCount(0);
  await expect(solid.getByText(/No matching topics/)).toBeVisible();
  await search.fill("");
  await expect(rows).toHaveCount(20);
  const first = rows.first();
  await first.getByRole("link").press("Enter");
  await expect(first.locator("[data-source]")).toBeVisible();
  await expect(first.locator("[data-source]")).toContainText("Record club calendar");
  assert.equal(new URL(solid.url()).hash, "#evidence-" + views["Twenty topics"].digest + "-bread-vinyl");
  await solid.setViewportSize({ width: 1440, height: 900 });
  assert.ok(await solid.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  assert.deepEqual(errors, []);
  console.log("Solid reader and pinned static reader agreed on " + comparisons + " fictional scenarios. Search, citation, anchor and width checks passed.");
} finally {
  await browser.close();
}
