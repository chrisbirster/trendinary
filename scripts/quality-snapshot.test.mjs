import test from "node:test";
import assert from "node:assert/strict";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { summarizeChart } from "./audit-sources.mjs";
import { dailySnapshot, summarizeWeek, saveDaily, loadWeek } from "./quality-snapshot.mjs";
function fixture(day) {
  return dailySnapshot({
    audited_at: day+"T12:00:00Z", release: "v1.0.0", commit: "fixture",
    chart: summarizeChart([{ rank:1, slug:"vlogmas", category:"SEASONAL",
      sources:[{domain:"example.com"},{domain:"www.example.com"}],
      provenance:{ discovery_channels:["rss","RSS","mastodon"], platforms:["Web","Mastodon"] } }]),
    sources:{rows:[{id:"mastodon:test:tags",state:"healthy",enabled:true}]},
    scanner:{},jetstream:{},limitations:[],
  });
}
test("counts publisher, channel and platform separately", () => {
  const r = summarizeWeek([fixture("2026-12-01"),fixture("2026-12-02")],"2026-12-07");
  assert.equal(r.days_observed,2); assert.equal(r.days_missing,5);
  assert.equal(r.chart_slots,2); assert.equal(r.culture_slots,2);
  assert.deepEqual(r.publishers,[{name:"example.com",appearances:2}]);
  assert.deepEqual(r.discovery_channels,[{name:"mastodon",appearances:2},{name:"rss",appearances:2}]);
  assert.equal(r.source_health[0].states.healthy,2);
});
test("missing observations are not zero contribution", () => {
  const r = summarizeWeek([],"2026-12-07");
  assert.equal(r.days_missing,7); assert.equal(r.days_observed,0);
});
test("reject duplicate and out-of-window days", () => {
  assert.throws(()=>summarizeWeek([fixture("2026-12-01"),fixture("2026-12-01")],"2026-12-07"));
  assert.throws(()=>summarizeWeek([fixture("2026-11-30")],"2026-12-07"));
});
test("snapshot does not overwrite existing daily evidence", async () => {
  const dir=await mkdtemp(join(tmpdir(),"trendinary-audit-"));
  try {
    const s=fixture("2026-12-01");
    assert.equal(await saveDaily(dir,s),true);
    assert.equal(await saveDaily(dir,{...s,release:"changed"}),false);
    const rows=await loadWeek(dir,"2026-12-07");
    assert.equal(rows.length,1); assert.equal(rows[0].release,"v1.0.0");
    assert.equal((await loadWeek(dir,"2026-12-08")).length,0);
  } finally { await rm(dir,{recursive:true,force:true}); }
});
test("invalid dates and path traversal rejected", async () => {
  assert.throws(()=>summarizeWeek([],"2026-02-30"));
  await assert.rejects(saveDaily(".",{day:"../bad"}));
});
