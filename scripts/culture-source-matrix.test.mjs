import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

test("culture matrix documents all benchmark classes and safety gates", async () => {
  const doc = await readFile(new URL("../docs/culture-source-matrix.md", import.meta.url), "utf8");
  for (const term of ["Viral sound", "Meme", "Viral moment", "Participatory", "Seasonal", "Entertainment", "Google Trending Now RSS", "Mastodon", "TikTok direct activity (unavailable)", "256 MB", "no new dependencies", "permission, robots, response-size"]) {
    assert.ok(doc.includes(term), "missing matrix requirement: " + term);
  }
});
