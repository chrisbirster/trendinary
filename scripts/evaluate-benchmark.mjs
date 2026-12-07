import { readBoundedJSON, benchmark } from "./source-coverage.mjs";
import { pathToFileURL } from "node:url";

const LABELS = ["trend", "negative", "non-trend"];
const STATES = new Set(["yes", "no", "unknown"]);
const normalize = s => s.normalize("NFKC").trim().toLowerCase();
const blank = () => ({total:0,observable:0,unobservable:0,observability_unknown:0,detected:0,not_detected:0,outcome_unknown:0,observable_detected:0,observable_not_detected:0,observable_outcome_unknown:0});
const ratio = (a,b) => b>0 ? a/b : null;

export function evaluate(batches,schema,observations=[]) {
  benchmark(batches,schema);
  const rows=batches.flat();
  if(!Array.isArray(observations)||observations.length>rows.length)throw new Error("invalid observation count");
  const known=new Map(rows.map(r=>[normalize(r.topic),r]));
  const observed=new Map();
  for(const r of observations){
    if(!r||typeof r!=="object"||Array.isArray(r)||Object.keys(r).length!==4||
       typeof r.topic!=="string"||r.topic.length>200||
       !STATES.has(r.observable)||!STATES.has(r.detected)||
       typeof r.evidence_ref!=="string"||r.evidence_ref.length>512||!r.evidence_ref.trim()||
       /[\u0000-\u001f\u007f]/.test(r.evidence_ref))throw new Error("invalid reviewed observation");
    const key=normalize(r.topic);
    if(!known.has(key)||observed.has(key))throw new Error("unknown or duplicate topic");
    // A positive detection is evidence of at least one observable pathway.
    // Negative detection with unknown observability is allowed, but not recall evidence.
    if(r.detected==="yes"&&r.observable!=="yes")throw new Error("inconsistent detection and observability");
    observed.set(key,r);
  }
  const by_label=Object.fromEntries(LABELS.map(l=>[l,blank()]));
  for(const row of rows){
    const r=observed.get(normalize(row.topic))??{observable:"unknown",detected:"unknown"};
    const g=by_label[row.label];g.total++;
    g[r.observable==="yes"?"observable":r.observable==="no"?"unobservable":"observability_unknown"]++;
    g[r.detected==="yes"?"detected":r.detected==="no"?"not_detected":"outcome_unknown"]++;
    if(r.observable==="yes")g[r.detected==="yes"?"observable_detected":r.detected==="no"?"observable_not_detected":"observable_outcome_unknown"]++;
  }
  const p=by_label.trend,n=by_label.negative;
  const denominator=p.observable_detected+p.observable_not_detected;
  return {version:1,records:rows.length,reviewed_rows:observed.size,by_label,
    observable_positive_recall:{numerator:p.observable_detected,denominator,value:ratio(p.observable_detected,denominator),excluded_unknown_outcome:p.observable_outcome_unknown},
    negative_chart_appearances:{numerator:n.detected,denominator:n.detected+n.not_detected,unknown:n.outcome_unknown},
    measured_precision:null,
    limitations:["Operator-reviewed claims only; evidence references are not fetched or independently verified.","Recall is conditional on known observable positives with known outcomes, not full benchmark recall.","Negative appearances are not a chart-wide false-positive rate.","Use a consistent observation window and frozen dataset; no historical coverage inferred."]};
}

async function main(){
  const args=process.argv.slice(2);
  if(args.length>1)throw new Error("usage: node scripts/evaluate-benchmark.mjs [reviewed-observations.json]");
  const root=new URL("../docs/v2/ground-truth/",import.meta.url);
  const schema=await readBoundedJSON(new URL("schema.json",root));
  const batches=await Promise.all(["001","002","003"].map(n=>readBoundedJSON(new URL("batch-"+n+".json",root))));
  const observations=args.length?await readBoundedJSON(args[0]):[];
  console.log(JSON.stringify(evaluate(batches,schema,observations),null,2));
}
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href)main().catch(e=>{console.error(e.message);process.exitCode=1;});
