// Run from the baseline repository root. Compile only the unmounted component.
// All documents and scripts are fulfilled in memory, even the preview control.
import assert from "node:assert/strict";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { build } from "vite";
import { chromium, expect } from "@playwright/test";

if (!process.argv[2]) throw Error("Supply a pinned checkout of v2/edition-fixtures.mjs");
const { scenarios, billboardPage, inline } = await import(pathToFileURL(resolve(process.argv[2])).href);
const legacy = process.argv[3] === "--legacy";
const control = billboardPage();
// Consume the builder's exact answers. The Solid reader cannot infer or
// repair a missing citation from raw notes or from the comparison payload.
const views = JSON.parse(control.match(/^  const states=(.*)$/m)[1]);
const raw = scenarios();
assert.deepEqual(Object.keys(views), Object.keys(raw));
for (const [label, { comparison, ...original }] of Object.entries(raw)) {
  const cards = views[label].cards.map(({ support, answers, windows, ...row }) => {
    if (original.state === "current" && !legacy) {
      assert.equal(answers.length, 3);
      assert.equal(windows.length, 2);
      assert.ok(["single", "supported"].includes(support));
    } else assert.deepEqual([support, answers, windows], [undefined, undefined, undefined]);
    return row;
  });
  assert.deepEqual({ ...views[label], cards }, original);
}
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
        const view = views[label];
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
    const enriched = !legacy && view.state === "current";
    await expect(rows.locator("[data-answer]")).toHaveCount(enriched ? view.cards.length * 3 : 0);
    await expect(rows.locator("[data-windows]")).toHaveCount(enriched ? view.cards.length : 0);
    if (view.cutoff) {
      const cutoff = new Date(view.cutoff).toISOString().slice(0, 16).replace("T", " ") + " UTC";
      await expect(solid.getByText("Evidence through " + cutoff, { exact: false })).toBeVisible();
    }
    assert.ok(await solid.evaluate(() => document.documentElement.scrollWidth <= innerWidth), label);
    comparisons++;
  }
  await select("Twenty topics");
  if (!legacy) {
    const full = views["Twenty topics"];
    assert.equal(full.cards.length, 20);
    const detail = reference.locator("#topic-view");
    for (const [i, card] of full.cards.entries()) {
      await reference.goto(origin + "/reference#reader/top-20/" + card.id + "/" + full.digest);
      await expect(detail.locator("h1")).toHaveText(card.name);
      const row = rows.nth(i);
      assert.deepEqual(await row.locator("[data-windows] p").allTextContents(), await detail.locator(".window p").allTextContents());
      const claims = row.locator("[data-answer]");
      assert.deepEqual(await claims.locator("summary").allTextContents(), await detail.locator(".answers summary").allTextContents());
      assert.deepEqual(await claims.locator("p:first-of-type").allTextContents(), await detail.locator(".answers p").allTextContents());
      const references = await claims.locator("a").evaluateAll(links => links.map(link => [
        link.dataset.ref, document.getElementById(link.hash.slice(1))?.dataset.record,
      ]));
      assert.deepEqual(references, card.answers.flatMap(a => a.refs.map(id => [id, id])));
      assert.equal(references.length, await detail.locator(".answers button").count());
    }
    const why = rows.first().locator("[data-answer]").last();
    await why.locator("summary").press("Enter");
    await expect(why).toContainText("do not establish what caused it");
    await why.locator("a").first().press("Enter");
    const record = rows.first().locator('[data-record="bread-vinyl-note-0"]');
    await expect(record).toBeVisible();
    await expect(record).toBeFocused();
    await expect(record).toContainText("Bakery counter sign");
    console.log("Matched 60 answers and 40 hourly windows on 20 topic pages, including citation targets.");
  }
  const search = solid.getByRole("searchbox", { name: "Find a topic" });
  await search.fill("pocket kites");
  await expect(rows).toHaveCount(1);
  await expect(rows).toContainText("#20");
  await expect(rows).toContainText("Change unknown");
  await rows.locator("[data-proof] summary").press("Enter");
  await expect(rows.locator("[data-source]")).toBeVisible();
  await expect(rows.locator("[data-source]")).toContainText("Toy shop folding guide");
  await search.fill("missing example");
  await expect(rows).toHaveCount(0);
  await expect(solid.getByText(/No matching topics/)).toBeVisible();
  await search.fill("");
  await expect(rows).toHaveCount(20);
  const first = rows.first();
  await first.locator("h2 a").press("Enter");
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
