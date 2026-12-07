import { open } from "node:fs/promises";
import { fileURLToPath, pathToFileURL } from "node:url";

const MAX_BYTES = 2 * 1024 * 1024;
const MAX_SOURCES = 512;
const FAMILIES = ["bluesky", "mastodon", "google-trends", "global-voices", "news-tech-rss"];
const CAPABILITY = {
  "ACTIVISM": [
    "H",
    "M",
    "M",
    "H",
    "M"
  ],
  "AESTHETIC": [
    "M",
    "L",
    "M",
    "L",
    "L"
  ],
  "ANIMALS": [
    "M",
    "M",
    "M",
    "L",
    "M"
  ],
  "APPS": [
    "H",
    "M",
    "M",
    "L",
    "H"
  ],
  "BUSINESS": [
    "M",
    "L",
    "M",
    "L",
    "H"
  ],
  "CONSUMER": [
    "M",
    "L",
    "H",
    "L",
    "M"
  ],
  "DANCE": [
    "L",
    "L",
    "M",
    "L",
    "L"
  ],
  "ENTERTAINMENT": [
    "M",
    "M",
    "H",
    "M",
    "M"
  ],
  "FASHION": [
    "M",
    "L",
    "M",
    "L",
    "L"
  ],
  "FINANCE": [
    "M",
    "M",
    "H",
    "L",
    "M"
  ],
  "FOOD": [
    "M",
    "L",
    "M",
    "M",
    "L"
  ],
  "GAMES": [
    "H",
    "M",
    "H",
    "L",
    "H"
  ],
  "LIFESTYLE": [
    "M",
    "L",
    "M",
    "L",
    "L"
  ],
  "MEME": [
    "H",
    "M",
    "M",
    "M",
    "L"
  ],
  "MUSIC": [
    "M",
    "L",
    "H",
    "M",
    "M"
  ],
  "NEWS": [
    "H",
    "M",
    "H",
    "M",
    "H"
  ],
  "PARTICIPATORY": [
    "H",
    "M",
    "M",
    "L",
    "L"
  ],
  "POLITICS_ECON": [
    "M",
    "M",
    "M",
    "M",
    "H"
  ],
  "POLITICS_LOCAL": [
    "L",
    "L",
    "L",
    "L",
    "M"
  ],
  "PROMOTIONAL": [
    "M",
    "L",
    "L",
    "L",
    "M"
  ],
  "SCIENCE": [
    "M",
    "M",
    "M",
    "L",
    "H"
  ],
  "SEASONAL": [
    "H",
    "M",
    "H",
    "M",
    "L"
  ],
  "SECURITY": [
    "M",
    "M",
    "M",
    "L",
    "H"
  ],
  "SLANG": [
    "H",
    "M",
    "M",
    "M",
    "L"
  ],
  "SPORTS_LOCAL": [
    "L",
    "L",
    "L",
    "L",
    "L"
  ],
  "TECH": [
    "H",
    "M",
    "M",
    "L",
    "H"
  ],
  "WORKPLACE": [
    "M",
    "M",
    "M",
    "M",
    "M"
  ]
};
const REGISTRY = [
  {
    "id": "google-trends-us",
    "name": "Google Trends · Trending Now (US)",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "global-voices",
    "name": "Global Voices",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-top",
    "name": "WIRED · Top Stories",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-business",
    "name": "WIRED · Business",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-ai",
    "name": "WIRED · AI",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-culture",
    "name": "WIRED · Culture",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-gear",
    "name": "WIRED · Gear",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-ideas",
    "name": "WIRED · Ideas",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-science",
    "name": "WIRED · Science",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-security",
    "name": "WIRED · Security",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-backchannel",
    "name": "WIRED · Backchannel",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "wired-guides",
    "name": "WIRED · Guides",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-all",
    "name": "Ars Technica · All",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-features",
    "name": "Ars Technica · Features",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-tech",
    "name": "Ars Technica · Technology Lab",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-gadgets",
    "name": "Ars Technica · Gear & Gadgets",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-policy",
    "name": "Ars Technica · Tech Policy",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-apple",
    "name": "Ars Technica · Apple",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-gaming",
    "name": "Ars Technica · Gaming",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-science",
    "name": "Ars Technica · Science",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "ars-cars",
    "name": "Ars Technica · Cars",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-top",
    "name": "ABC News · Top Stories",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-us",
    "name": "ABC News · U.S.",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-international",
    "name": "ABC News · International",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-politics",
    "name": "ABC News · Politics",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-business",
    "name": "ABC News · Business",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-technology",
    "name": "ABC News · Technology",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-health",
    "name": "ABC News · Health",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "abc-entertainment",
    "name": "ABC News · Entertainment",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": false
  },
  {
    "id": "abc-gma",
    "name": "ABC News · Good Morning America",
    "kind": "rss",
    "policy": "PolicyTermsReview",
    "default_enabled": false
  },
  {
    "id": "abc-most-read",
    "name": "ABC News · Most Read",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": false
  },
  {
    "id": "techcrunch",
    "name": "TechCrunch",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "nist-news",
    "name": "NIST · News",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "nist-cyber",
    "name": "NIST · Cybersecurity",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "nist-it",
    "name": "NIST · Information Technology",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "jpl-news",
    "name": "NASA JPL · News",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": false
  },
  {
    "id": "jpl-cneos",
    "name": "NASA JPL · CNEOS",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "cisa-news",
    "name": "CISA · News",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "cisa-advisories",
    "name": "CISA · Cybersecurity Advisories",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "cisa-blog",
    "name": "CISA · Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "aws-news",
    "name": "AWS News Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "aws-security",
    "name": "AWS Security Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "aws-architecture",
    "name": "AWS Architecture Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "github-blog",
    "name": "GitHub Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "cloudflare-blog",
    "name": "Cloudflare Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "mozilla-blog",
    "name": "Mozilla Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "mozilla-hacks",
    "name": "Mozilla Hacks",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "bleepingcomputer",
    "name": "BleepingComputer",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "krebs",
    "name": "Krebs on Security",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "go-blog",
    "name": "Go Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "node-blog",
    "name": "Node.js Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "deno-blog",
    "name": "Deno Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": false
  },
  {
    "id": "typescript-blog",
    "name": "TypeScript Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "swift-blog",
    "name": "Swift Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "vercel-blog",
    "name": "Vercel Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "supabase-blog",
    "name": "Supabase Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "stripe-blog",
    "name": "Stripe Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "google-developers",
    "name": "Google Developers Blog",
    "kind": "rss",
    "policy": "PolicyOfficialRSS",
    "default_enabled": true
  },
  {
    "id": "gdelt",
    "name": "GDELT",
    "kind": "api",
    "policy": "PolicyOfficialAPI",
    "default_enabled": false
  },
  {
    "id": "ap-media-api",
    "name": "Associated Press Media API",
    "kind": "api",
    "policy": "PolicyLicenseRequired",
    "default_enabled": false
  },
  {
    "id": "youtube-api",
    "name": "YouTube Data API",
    "kind": "api",
    "policy": "PolicyOfficialAPI",
    "default_enabled": false
  },
  {
    "id": "newsdata-api",
    "name": "NewsData",
    "kind": "api",
    "policy": "PolicyOfficialAPI",
    "default_enabled": false
  },
  {
    "id": "google-trends-api",
    "name": "Google Trends API (alpha)",
    "kind": "api",
    "policy": "PolicyOfficialAPI",
    "default_enabled": false
  }
];

const count = v => Number.isSafeInteger(v) && v >= 0 ? v : null;
const time = v => typeof v === "string" && Date.parse(v) > 0 ? Date.parse(v) : null;
const object = v => v !== null && typeof v === "object" && !Array.isArray(v);
const validId = v => typeof v === "string" && v.length > 0 && v.length <= 256;
function array(v, max, label) {
  if (!Array.isArray(v) || v.length > max) throw new Error("invalid " + label);
  return v;
}
export async function readBoundedJSON(path) {
  const f = await open(path, "r");
  try {
    const bytes = Buffer.alloc(MAX_BYTES + 1);
    let n = 0;
    while (n < bytes.length) {
      const { bytesRead } = await f.read(bytes, n, bytes.length-n, null);
      if (!bytesRead) break;
      n += bytesRead;
    }
    if (n > MAX_BYTES) throw new Error("input exceeds byte budget");
    return JSON.parse(new TextDecoder("utf-8", {fatal:true}).decode(bytes.subarray(0,n)));
  } finally { await f.close(); }
}
export function benchmark(batches, schema) {
  const groups = new Map(), topics = new Set();
  const labels = {trend:0,negative:0,"non-trend":0};
  if (!object(schema?.items?.properties)) throw new Error("invalid schema");
  const props = schema.items.properties;
  for (const batch of array(batches, 32, "batches")) {
    if (!array(batch, 200, "batch").length) throw new Error("empty batch");
    for (const r of batch) {
      if (!object(r) || Object.keys(r).length !== schema.items.required.length ||
          schema.items.required.some(k => !Object.hasOwn(r,k))) throw new Error("invalid benchmark fields");
      for (const [k,v] of Object.entries(r)) {
        const p = props[k];
        if (!p || typeof v !== "string" || (p.enum && !p.enum.includes(v)) ||
            (p.minLength && v.length < p.minLength) || (p.maxLength && v.length > p.maxLength) ||
            (p.pattern && !new RegExp(p.pattern).test(v))) throw new Error("invalid benchmark field: "+k);
      }
      const d = r.first_seen_date;
      if (!/^\d{4}-(0[1-9]|1[0-2])$/.test(d) &&
          !(/^\d{4}-\d{2}-\d{2}$/.test(d) && Number.isFinite(Date.parse(d)) &&
          new Date(d).toISOString().slice(0,10) === d)) throw new Error("invalid benchmark date");
      const u = new URL(r.evidence_url);
      if (u.protocol !== "https:" || u.username || u.password) throw new Error("invalid benchmark URL");
      const key = r.topic.normalize("NFKC").trim().toLowerCase();
      if (!key || topics.has(key)) throw new Error("duplicate or empty topic");
      topics.add(key); labels[r.label]++;
      const g = groups.get(r.category) ?? {category:r.category,trend:0,negative:0,"non-trend":0,observable_unknown:0};
      g[r.label]++; g.observable_unknown++;
      groups.set(r.category,g);
    }
  }
  return {total:topics.size,labels,observable_unknown:topics.size,
    strata:[...groups.values()].sort((a,b)=>a.category.localeCompare(b.category)).map(g=>({...g,
      capabilities:Object.fromEntries(FAMILIES.map((f,i)=>[f,CAPABILITY[g.category]?.[i]??null]))})),
    measured_recall:null, measured_precision:null};
}
export function sourceEvidence(raw, now) {
  if (!object(raw) || !validId(raw.id)) throw new Error("invalid source");
  const enabled = typeof raw.enabled === "boolean" ? raw.enabled : null;
  const attempts = count(raw.attempts), successes = count(raw.successes), produced = count(raw.signals_produced);
  const cached = count(raw.cached_signals), failures = count(raw.failures);
  const last = time(raw.last_success_at), next = time(raw.next_run_at);
  const cadence = count(raw.cadence);
  let state = "unknown";
  if (enabled === false) state = "disabled";
  else if (enabled === true) {
    if (raw.in_flight === true) state = "in-flight";
    else if ((failures !== null && failures > 0) || (typeof raw.last_error==="string" && raw.last_error)) state="failing";
    else if (attempts === 0) state=next!==null&&next>now?"scheduled":"never-attempted";
    else if (successes === 0) state="never-succeeded";
    else if (last!==null && last<=now && (raw.kind==="stream" || (cadence!==null && cadence>0))) {
      const age = raw.kind==="stream"?600000:Math.max(cadence/1e6*2,900000);
      if(now-last>age) state="stale";
      else if (cached>0 || (raw.kind==="stream" && produced>0)) state="producing";
      else if(cached===0 && produced===0) state="healthy-empty";
      else if(cached===0 && produced>0) state="historical-output-only";
    }
  }
  return {id:raw.id,enabled,state,attempts,successes,signals_produced:produced,cached_signals:cached,
    failures,http_requests:count(raw.http_requests),not_modified:count(raw.not_modified),
    last_success_at:last===null?null:new Date(last).toISOString(),
    success_fraction:attempts>0&&successes!==null&&successes<=attempts?successes/attempts:null,
    output_per_success:successes>0&&produced!==null?produced/successes:null};
}
export function report({batches,schema,sample=null}) {
  const data = benchmark(batches,schema);
  if (sample!==null && (!object(sample)||time(sample.captured_at)===null)) throw new Error("invalid sample timestamp");
  const rows = sample?.sources===undefined?null:array(sample.sources,MAX_SOURCES,"sources");
  const observed = new Map();
  for (const raw of rows??[]) {
    const row=sourceEvidence(raw,time(sample.captured_at));
    if(observed.has(row.id)) throw new Error("duplicate source ID");
    observed.set(row.id,row);
  }
  const inventory = REGISTRY.map(r=>({...r,observation:observed.get(r.id)??null}));
  const additional = [...observed.values()].filter(r=>!REGISTRY.some(c=>c.id===r.id));
  const chart = sample?.chart===undefined?null:array(sample.chart,20,"chart");
  const channels=new Map(),platforms=new Map(),publishers=new Map(),slugs=new Set();
  let missingChannels=0;
  for(const t of chart??[]) {
    if(!object(t)||!validId(t.slug)||slugs.has(t.slug))throw new Error("invalid or duplicate chart slug");
    slugs.add(t.slug);
    if(t.discovery_channels===undefined||t.discovery_channels?.length===0)missingChannels++;
    for(const [key,map] of [["discovery_channels",channels],["platforms",platforms],["publishers",publishers]]) {
      for(const v of new Set(array(t[key]??[],MAX_SOURCES,key))) {
        if(!validId(v))throw new Error("invalid attribution");
        map.set(v,(map.get(v)??0)+1);
      }
    }
  }
  return {version:1,benchmark:data,source_inventory:inventory,additional_observed_sources:additional,
    source_sample_present:rows!==null, captured_at:sample?.captured_at??null,
    chart:chart===null?null:{slots:chart.length,missing_channel_slots:missingChannels,
      channel_appearances:Object.fromEntries(channels),platform_appearances:Object.fromEntries(platforms),
      publisher_appearances:Object.fromEntries(publishers)},
    unsupported_modalities:["direct TikTok collection","audio fingerprinting","video/dance recognition"],
    limitations:["Static capabilities from M1 baseline, not observed recall.","Missing source rows are unknown, not disabled.",
      "Registry defaults are a code inventory, not deployed configuration; runtime-only adapters are listed separately.",
      "Counters are process-local; cache hits and repeated items are not unique observations.",
      "No per-topic evidence or historical backfill inferred from aggregate counters.",
      "Google Trends operational recovery unknown until owner verifies nonzero output.",
      "Chart appearances do not establish causal source contribution."]};
}
async function main() {
  const args=process.argv.slice(2);
  if(args.length>1)throw new Error("usage: node scripts/source-coverage.mjs [operator-sample.json]");
  const root=new URL("../docs/v2/ground-truth/",import.meta.url);
  const schema=await readBoundedJSON(fileURLToPath(new URL("schema.json",root)));
  const batches=await Promise.all(["001","002","003"].map(n=>readBoundedJSON(fileURLToPath(new URL("batch-"+n+".json",root)))));
  console.log(JSON.stringify(report({batches,schema,sample:args.length?await readBoundedJSON(args[0]):null}),null,2));
}
if(process.argv[1]&&import.meta.url===pathToFileURL(process.argv[1]).href)main().catch(e=>{console.error(e.message);process.exitCode=1;});
