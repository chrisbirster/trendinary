import test from "node:test";
import assert from "node:assert/strict";
import {evaluate} from "./evaluate-benchmark.mjs";
import {readBoundedJSON} from "./source-coverage.mjs";
const root=new URL("../docs/v2/ground-truth/",import.meta.url);
const schema=await readBoundedJSON(new URL("schema.json",root));
const batches=await Promise.all(["001","002","003"].map(n=>readBoundedJSON(new URL("batch-"+n+".json",root))));
const positives=batches.flat().filter(r=>r.label==="trend"), negatives=batches.flat().filter(r=>r.label==="negative");
const observation=(row,observable,detected)=>({topic:row.topic,observable,detected,evidence_ref:"synthetic fixture"});
test("unreviewed benchmark has no measured recall",()=>{
 const r=evaluate(batches,schema);
 assert.equal(r.records,103);assert.equal(r.by_label.trend.observability_unknown,72);
 assert.equal(r.observable_positive_recall.value,null);assert.equal(r.measured_precision,null);
});
test("conditional recall and negative appearances keep unknowns separate",()=>{
 const r=evaluate(batches,schema,[observation(positives[0],"yes","yes"),observation(positives[1],"yes","no"),observation(positives[2],"yes","unknown"),observation(positives[3],"unknown","no"),observation(negatives[0],"yes","yes")]);
 assert.deepEqual(r.observable_positive_recall,{numerator:1,denominator:2,value:.5,excluded_unknown_outcome:1});
 assert.deepEqual(r.negative_chart_appearances,{numerator:1,denominator:1,unknown:30});
 assert.equal(r.by_label["non-trend"].total,0);
});
test("reject inconsistent or duplicate review claims",()=>{
 const a=observation(positives[0],"yes","yes");
 assert.throws(()=>evaluate(batches,schema,[a,a]),/duplicate/);
 assert.throws(()=>evaluate(batches,schema,[{...a,topic:"not a benchmark topic"}]),/unknown/);
 assert.throws(()=>evaluate(batches,schema,[{...a,observable:"unknown"}]),/inconsistent/);
 assert.throws(()=>evaluate(batches,schema,[{...a,evidence_ref:""}]),/invalid/);
});
