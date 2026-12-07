import { readBoundedJSON } from "./source-coverage.mjs";
import { pathToFileURL } from "node:url";

export const GATES = Object.freeze([
  "metadata", "exact_head_ci", "branch_flow", "security", "migration_plan",
  "published_release", "deployment_identity", "production_smoke",
  "memory_budget", "source_health", "holdout_split", "quality_thresholds",
  "quality_evaluation", "privacy_attribution", "deferred_risks"
]);
const sha = v => typeof v==="string" && /^[0-9a-f]{40}$/.test(v);
const version = v => typeof v==="string" && /^\d+\.\d+\.\d+(?:-rc\.\d+)?$/.test(v);
const obj = v => v!==null && typeof v==="object" && !Array.isArray(v);
const reference = v => typeof v==="string" && v.length<=512 && v.trim().length>0 && !/[\u0000-\u001f\u007f]/.test(v);
const timestamp = v => typeof v==="string" && v.length<=40 && /^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d{1,3})?Z$/.test(v) && Number.isFinite(Date.parse(v)) && new Date(v).toISOString().slice(0,19)===v.slice(0,19);

// This is an operator evidence checklist, not an independent attestation.
// Never infer a pass from a release number or the presence of a reference.
export function readiness(input) {
  if(!obj(input)||Object.keys(input).some(k=>!["candidate","as_of","evidence"].includes(k))||
      !obj(input.candidate)||Object.keys(input.candidate).length!==2||
      !sha(input.candidate.commit)||!version(input.candidate.version)||!timestamp(input.as_of)||
      !Array.isArray(input.evidence)||input.evidence.length>GATES.length)throw new Error("invalid readiness input");
  const {candidate,as_of}=input;
  const records=new Map();
  for(const row of input.evidence){
    if(!obj(row)||Object.keys(row).length!==5||!GATES.includes(row.gate)||
       !["pass","fail","unknown"].includes(row.status)||!sha(row.commit)||
       !timestamp(row.observed_at)||!reference(row.evidence_ref))throw new Error("invalid gate evidence");
    if(records.has(row.gate))throw new Error("duplicate gate");
    if(row.commit!==candidate.commit)throw new Error("evidence commit mismatch");
    if(Date.parse(row.observed_at)>Date.parse(as_of))throw new Error("future evidence");
    records.set(row.gate,row);
  }
  const gates=GATES.map(gate=>{
    const row=records.get(gate);
    return {gate,status:row?.status??"unknown",observed_at:row?.observed_at??null,
      evidence_ref:row?.evidence_ref??null};
  });
  const counts={pass:0,fail:0,unknown:0};
  for(const g of gates)counts[g.status]++;
  return {schema_version:1,candidate,as_of,counts,gates,
    disposition:counts.fail?"blocked":counts.unknown?"incomplete":"reviewable",
    limitations:["Operator-reported gate statuses and references only; not independently verified.",
      "Reviewable is not deployment approval, release authorization or proof of benchmark quality.",
      "No missing gate is treated as passed. No production or external request is made."]};
}

async function main(){
  const args=process.argv.slice(2);
  if(args.length!==1)throw new Error("usage: node scripts/release-readiness.mjs <local-evidence.json>");
  const result=readiness(await readBoundedJSON(args[0]));
  console.log(JSON.stringify(result,null,2));
  if(result.disposition!=="reviewable")process.exitCode=2;
}
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href)main().catch(e=>{console.error(e.message);process.exitCode=1;});
