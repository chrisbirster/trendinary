import test from "node:test";
import assert from "node:assert/strict";
import { readBoundedJSON, report, sourceEvidence } from "./source-coverage.mjs";
import { mkdtemp, writeFile, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
const root=new URL("../docs/v2/ground-truth/",import.meta.url);
const schema=await readBoundedJSON(new URL("schema.json",root));
const batches=await Promise.all(["001","002","003"].map(n=>readBoundedJSON(new URL("batch-"+n+".json",root))));
const captured_at="2026-12-06T12:00:00Z", now=Date.parse(captured_at);
const source={id:"google-trends-us",enabled:true,kind:"rss",cadence:900000000000,attempts:2,successes:2,signals_produced:0,cached_signals:0,last_success_at:captured_at};
test("actual dataset counts and unknowns",()=>{
 const r=report({batches,schema});
 assert.equal(r.benchmark.total,103);assert.deepEqual(r.benchmark.labels,{trend:72,negative:31,"non-trend":0});
 assert.equal(r.benchmark.observable_unknown,103);assert.equal(r.benchmark.measured_recall,null);
 assert.equal(r.chart,null);assert.ok(r.source_inventory.length>0);assert.ok(r.source_inventory.every(s=>s.observation===null));
});
test("absence differs from zero and historical output",()=>{
 assert.equal(sourceEvidence({id:"x",enabled:true},now).attempts,null);
 assert.equal(sourceEvidence(source,now).state,"healthy-empty");
 assert.equal(sourceEvidence({...source,signals_produced:5},now).state,"historical-output-only");
 assert.equal(sourceEvidence({...source,cached_signals:1},now).state,"producing");
 assert.equal(sourceEvidence({...source,last_success_at:"2026-12-05T12:00:00Z"},now).state,"stale");
 assert.equal(sourceEvidence({...source,enabled:false},now).state,"disabled");
 assert.equal(sourceEvidence({...source,attempts:0,next_run_at:"2026-12-06T12:05:00Z"},now).state,"scheduled");
 assert.equal(sourceEvidence({...source,failures:1},now).state,"failing");
});
test("sample attribution distinct and bounded",()=>{
 const r=report({batches,schema,sample:{captured_at,sources:[source],chart:[{slug:"fixture",publishers:["a"],discovery_channels:["mastodon","mastodon"],platforms:["Mastodon"]}]}});
 assert.equal(r.chart.channel_appearances.mastodon,1);
 assert.equal(r.source_inventory.find(x=>x.id===source.id).observation.state,"healthy-empty");
 assert.equal(r.benchmark.observable_unknown,103);
 assert.throws(()=>report({batches,schema,sample:{captured_at,sources:[source,source]}}),/duplicate/);
 assert.throws(()=>report({batches,schema,sample:{captured_at,chart:Array(21).fill({})}}),/invalid chart/);
 assert.throws(()=>report({batches:[batches[0],batches[0]],schema}),/duplicate/);
 assert.throws(()=>report({batches:[[ {...batches[0][0],first_seen_date:"2026-02-30"} ]],schema}),/date/);
});
test("bounded file reader rejects oversized fixture",async()=>{
 const dir=await mkdtemp(join(tmpdir(),"coverage-"));
 try {const path=join(dir,"bad.json");await writeFile(path,Buffer.alloc(2*1024*1024+1));await assert.rejects(readBoundedJSON(path),/byte budget/);}
 finally{await rm(dir,{recursive:true,force:true});}
});
