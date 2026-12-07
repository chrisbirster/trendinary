import test from "node:test";
import assert from "node:assert/strict";
import { GATES, readiness } from "./release-readiness.mjs";

// Synthetic checklist fixtures only; these are not release attestations.
const commit="a".repeat(40), as_of="2026-12-06T12:00:00Z";
const candidate={version:"1.11.0",commit};
const evidence=(gate,status="pass")=>({gate,status,commit,observed_at:as_of,evidence_ref:"synthetic fixture"});
const input=rows=>({candidate,as_of,evidence:rows});
test("missing evidence never passes",()=>{
 const r=readiness(input([]));
 assert.deepEqual(r.counts,{pass:0,fail:0,unknown:GATES.length});
 assert.equal(r.disposition,"incomplete");
 assert.ok(r.gates.every(g=>g.evidence_ref===null));
});
test("failed gates block even when others unknown",()=>{
 const r=readiness(input([evidence("metadata"),evidence("production_smoke","fail")]));
 assert.equal(r.disposition,"blocked");assert.equal(r.counts.fail,1);
 assert.equal(r.counts.unknown,GATES.length-2);
});
test("all reported passes are reviewable, never automatic authorization",()=>{
 const r=readiness(input(GATES.map(g=>evidence(g))));
 assert.equal(r.disposition,"reviewable");
 assert.equal(r.counts.pass,GATES.length);
 assert.deepEqual(r,readiness(input(GATES.slice().reverse().map(g=>evidence(g)))));
});
test("reject mismatched, future, duplicate or malformed evidence",()=>{
 const row=evidence("metadata");
 assert.throws(()=>readiness(input([row,row])),/duplicate/);
 assert.throws(()=>readiness(input([{...row,commit:"b".repeat(40)}])),/mismatch/);
 assert.throws(()=>readiness(input([{...row,observed_at:"2026-12-06T12:01:00Z"}])),/future/);
 assert.throws(()=>readiness(input([{...row,observed_at:"2026-02-30T12:00:00Z"}])),/invalid/);
 assert.throws(()=>readiness(input([{...row,evidence_ref:""}])),/invalid/);
 assert.throws(()=>readiness(input([{...row,status:"green"}])),/invalid/);
 assert.throws(()=>readiness(input([{...row,gate:"invented"}])),/invalid/);
 assert.throws(()=>readiness(input(Array(GATES.length+1).fill(row))),/invalid/);
});
