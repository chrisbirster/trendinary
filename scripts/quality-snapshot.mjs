import { mkdir, open, readFile, link, unlink } from "node:fs/promises";
import { join } from "node:path";
import { randomUUID } from "node:crypto";
import { pathToFileURL } from "node:url";
import { runAudit, MAX_RESPONSE_BYTES } from "./audit-sources.mjs";

const DAY = 86400000;
const CULTURE = new Set(["MEME", "VIRAL_SOUND", "VIRAL_MOMENT", "PARTICIPATORY", "SEASONAL", "ENTERTAINMENT"]);
export function dailySnapshot(audit) {
  const { chart, sources } = audit;
  const date = new Date(audit.audited_at).toISOString();
  return {
    version: 1, day: date.slice(0, 10), audited_at: date,
    release: audit.release, commit: audit.commit,
    chart: {
      trend_count: chart.trend_count, valid_ranks: chart.valid_ranks,
      missing_provenance: chart.missing_provenance, wikipedia_only: chart.wikipedia_only,
      culture_count: chart.trends.filter(t => CULTURE.has(t.category.toUpperCase())).length,
      trends: chart.trends,
    },
    sources: sources.rows.map(({ id, state, enabled, last_success_at }) =>
      ({ id, state, enabled, last_success_at })),
    scanner: audit.scanner, jetstream: audit.jetstream,
    limitations: audit.limitations,
  };
}
export function summarizeWeek(snapshots, endDay) {
  const end = Date.parse(endDay + "T00:00:00Z");
  if (!Number.isFinite(end) || new Date(end).toISOString().slice(0, 10) !== endDay) throw new Error("invalid UTC day");
  if (snapshots.length > 7) throw new Error("too many daily snapshots");
  const days = new Set(), publishers = new Map(), channels = new Map(), platforms = new Map(), health = new Map();
  let slots = 0, culture = 0, fullCharts = 0, missing = 0, missingChannels = 0;
  const increment = (map, key) => map.set(key, (map.get(key) ?? 0) + 1);
  for (const snap of snapshots) {
    const time = Date.parse(snap.day + "T00:00:00Z");
    if (snap.version !== 1 || !Number.isFinite(time) || new Date(time).toISOString().slice(0,10) !== snap.day ||
        time > end || time < end - 6 * DAY || days.has(snap.day)) throw new Error("invalid or duplicate snapshot day");
    days.add(snap.day);
    if (!Array.isArray(snap.chart.trends) || snap.chart.trends.length > 20 ||
        !Array.isArray(snap.sources) || snap.sources.length > 512) throw new Error("snapshot exceeds row budget");
    if (snap.chart.trends.length === 20 && snap.chart.valid_ranks) fullCharts++;
    for (const trend of snap.chart.trends) {
      slots++;
      if (CULTURE.has(trend.category.toUpperCase())) culture++;
      if (!trend.publishers.length) missing++;
      if (!trend.discovery_channels.length) missingChannels++;
      for (const [values, map] of [[trend.publishers, publishers], [trend.discovery_channels, channels], [trend.platforms, platforms]]) {
        if (!Array.isArray(values) || values.length > 512 || values.some(v => typeof v !== "string" || v.length > 2048)) throw new Error("invalid attribution list");
        for (const value of new Set(values)) increment(map, value);
      }
    }
    for (const row of snap.sources) {
      if (!health.has(row.id)) health.set(row.id, new Map());
      increment(health.get(row.id), row.state);
    }
  }
  const ranked = map => [...map].map(([name, appearances]) => ({ name, appearances }))
    .sort((a,b) => b.appearances - a.appearances || a.name.localeCompare(b.name));
  return {
    end_day: endDay, days_observed: days.size, days_missing: 7-days.size,
    chart_slots: slots, full_charts: fullCharts, culture_slots: culture,
    missing_publisher_slots: missing, missing_channel_slots: missingChannels,
    publishers: ranked(publishers), discovery_channels: ranked(channels), platforms: ranked(platforms),
    source_health: [...health].sort(([a],[b]) => a.localeCompare(b)).map(([id, states]) => ({id, states: Object.fromEntries(states)})),
    limitations: ["Daily samples, not continuous coverage or causal attribution.",
      "Adapter counters are process-local; do not sum or difference across samples.",
      "Culture labels are unvalidated; this is not precision or recall.",
      "Memory metrics unavailable in public API; inspect existing Fly memory logs separately."],
  };
}
async function readSnapshot(path) {
  const file = await open(path, "r");
  try {
    const buffer = Buffer.alloc(MAX_RESPONSE_BYTES + 1);
    let total = 0;
    while (total < buffer.length) {
      const { bytesRead } = await file.read(buffer, total, buffer.length-total, null);
      if (!bytesRead) break;
      total += bytesRead;
    }
    if (total > MAX_RESPONSE_BYTES) throw new Error("snapshot exceeds byte budget");
    return JSON.parse(buffer.subarray(0,total).toString("utf8"));
  } finally { await file.close(); }
}
export async function saveDaily(directory, snapshot) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(snapshot.day)) throw new Error("invalid snapshot day");
  const data = JSON.stringify(snapshot) + "\n";
  if (Buffer.byteLength(data) > MAX_RESPONSE_BYTES) throw new Error("snapshot exceeds byte budget");
  await mkdir(directory, { recursive: true });
  const target = join(directory, snapshot.day + ".json");
  const temp = join(directory, ".snapshot-" + randomUUID());
  const file = await open(temp, "wx", 0o600);
  try {
    try { await file.writeFile(data); } finally { await file.close(); }
    try { await link(temp,target); return true; }
    catch (error) { if (error.code === "EEXIST") return false; throw error; }
  } finally { await unlink(temp); }
}
export async function loadWeek(directory, endDay) {
  const end = Date.parse(endDay + "T00:00:00Z");
  if (!Number.isFinite(end) || new Date(end).toISOString().slice(0,10) !== endDay) throw new Error("invalid UTC day");
  const results = [];
  for (let offset = 6; offset >= 0; offset--) {
    const day = new Date(end-offset*DAY).toISOString().slice(0,10);
    try {
      const snapshot = await readSnapshot(join(directory, day+".json"));
      if (snapshot.day !== day) throw new Error("snapshot filename mismatch");
      results.push(snapshot);
    } catch (error) { if (error.code !== "ENOENT") throw error; }
  }
  return results;
}
async function main() {
  const [mode, directory, day, ...extra] = process.argv.slice(2);
  if (!directory || extra.length || !["capture","report"].includes(mode) || (mode === "capture" && day)) throw new Error("usage: quality-snapshot.mjs capture|report DIRECTORY [UTC-END-DAY]");
  const today = new Date().toISOString().slice(0,10);
  if (mode === "capture") {
    const snap = dailySnapshot(await runAudit());
    console.log(JSON.stringify({ day: snap.day, saved: await saveDaily(directory,snap), chart: snap.chart },null,2));
  } else console.log(JSON.stringify(summarizeWeek(await loadWeek(directory,day ?? today), day ?? today),null,2));
}
if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) main().catch(error => { console.error(error.message); process.exitCode = 1; });
