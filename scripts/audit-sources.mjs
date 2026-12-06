import { pathToFileURL } from "node:url";

export const MAX_RESPONSE_BYTES = 2 * 1024 * 1024;
export const REQUEST_TIMEOUT_MS = 15_000;
export const MAX_SOURCES = 512;
export const MAX_TRENDS = 20;

const DEFAULT_BASE_URL = "https://trendinary.com";

function integer(value) {
  return Number.isSafeInteger(value) && value >= 0
    ? value
    : 0;
}

function timestamp(value) {
  if (typeof value !== "string" || !value) {
    return null;
  }

  const time = Date.parse(value);

  if (!Number.isFinite(time) || time <= 0) {
    return null;
  }

  return time;
}

function string(value, fallback = "") {
  return typeof value === "string" && value.length
    ? value.slice(0, 2048)
    : fallback;
}

function boundedArray(value, max, name) {
  if (!Array.isArray(value)) {
    throw new Error(`${name} must be an array`);
  }

  if (value.length > max) {
    throw new Error(
      `${name} exceeds maximum length ${max}`,
    );
  }

  return value;
}

export async function fetchJSON(
  url,
  {
    fetchImpl = globalThis.fetch,
    timeoutMs = REQUEST_TIMEOUT_MS,
    maxBytes = MAX_RESPONSE_BYTES,
  } = {},
) {
  if (
    !Number.isSafeInteger(maxBytes) ||
    maxBytes <= 0 ||
    maxBytes > MAX_RESPONSE_BYTES
  ) {
    throw new Error("invalid response byte budget");
  }

  const signal = AbortSignal.timeout(timeoutMs);

  const response = await fetchImpl(url, {
    signal,
    redirect: "error",
    cache: "no-store",
    headers: {
      accept: "application/json",
      "user-agent": "Trendinary-source-audit/1.0",
    },
  });

  if (!response.ok) {
    await response.body?.cancel();

    throw new Error(
      `${url}: HTTP ${response.status}`,
    );
  }

  const contentLength = response.headers.get(
    "content-length",
  );

  if (
    contentLength !== null &&
    Number(contentLength) > maxBytes
  ) {
    await response.body?.cancel();

    throw new Error(
      `${url}: response exceeds byte budget`,
    );
  }

  if (!response.body) {
    throw new Error(`${url}: empty response`);
  }

  const reader = response.body.getReader();

  const buffer = new Uint8Array(maxBytes);

  let total = 0;

  try {
    while (true) {
      const { done, value } = await reader.read();

      if (done) {
        break;
      }

      if (value.byteLength > maxBytes - total) {
        throw new Error(
          `${url}: response exceeds byte budget`,
        );
      }

      buffer.set(value, total);

      total += value.byteLength;
    }
  } finally {
    await reader.cancel();
    reader.releaseLock();
  }

  const text = new TextDecoder("utf-8", {
    fatal: true,
  }).decode(buffer.subarray(0, total));

  return JSON.parse(text);
}

export function classifySource(
  source,
  now = Date.now(),
) {
  if (source.enabled !== true) {
    return "disabled";
  }

  const attempts = integer(source.attempts);
  const successes = integer(source.successes);

  const lastSuccess = timestamp(
    source.last_success_at,
  );

  const nextRun = timestamp(
    source.next_run_at,
  );

  if (source.in_flight === true) {
    return "in-flight";
  }

  if (
    integer(source.failures) > 0 ||
    source.last_error
  ) {
    return "failing";
  }

  if (attempts === 0) {
    if (nextRun !== null && nextRun > now) {
      return "scheduled";
    }

    return "never-attempted";
  }

  if (successes === 0 || lastSuccess === null) {
    return "never-succeeded";
  }

  // Source cadence is serialized by Go as nanoseconds.
  const cadenceMs =
    typeof source.cadence === "number" &&
    Number.isFinite(source.cadence) &&
    source.cadence > 0
      ? source.cadence / 1_000_000
      : 0;

  // Streams have no polling cadence. A real event
  // must have arrived within the last ten minutes.
  const allowedAge =
    source.kind === "stream"
      ? 10 * 60_000
      : Math.max(
          cadenceMs * 2,
          15 * 60_000,
        );

  if (now - lastSuccess > allowedAge) {
    return "stale";
  }

  if (
    integer(source.signals_produced) === 0 &&
    integer(source.cached_signals) === 0
  ) {
    return "healthy-empty";
  }

  return "healthy";
}

export function summarizeSources(
  rawSources,
  now = Date.now(),
) {
  const sources = boundedArray(
    rawSources,
    MAX_SOURCES,
    "sources",
  );

  const seen = new Set();

  const counts = {
    total: 0,
    enabled: 0,
    disabled: 0,
    attempted: 0,
    succeeded: 0,
    producing: 0,
    healthy: 0,
    "healthy-empty": 0,
    failing: 0,
    stale: 0,
    scheduled: 0,
    "never-attempted": 0,
    "never-succeeded": 0,
    "in-flight": 0,
  };

  const rows = [];

  for (const source of sources) {
    if (
      source === null ||
      typeof source !== "object"
    ) {
      throw new Error("invalid source entry");
    }

    const id = string(source.id);

    if (!id || seen.has(id)) {
      throw new Error(
        `missing or duplicate source ID: ${id}`,
      );
    }

    seen.add(id);

    const state = classifySource(source, now);

    const enabled = source.enabled === true;

    const attempts = integer(source.attempts);

    const successes = integer(source.successes);

    const signals = integer(
      source.signals_produced,
    );

    const cached = integer(
      source.cached_signals,
    );

    counts.total++;

    if (enabled) {
      counts.enabled++;

      if (attempts > 0) {
        counts.attempted++;
      }

      if (successes > 0) {
        counts.succeeded++;
      }

      if (signals > 0 || cached > 0) {
        counts.producing++;
      }
    }

    counts[state]++;

    rows.push({
      id,
      name: string(source.name, id),
      kind: string(source.kind, "unknown"),
      policy: string(source.policy, "unknown"),
      enabled,
      state,
      attempts,
      successes,
      failures: integer(source.failures),
      signals_produced: signals,
      cached_signals: cached,
      http_requests: integer(
        source.http_requests,
      ),
      not_modified: integer(
        source.not_modified,
      ),
      last_attempt_at:
        source.last_attempt_at ?? null,
      last_success_at:
        source.last_success_at ?? null,
      next_run_at:
        source.next_run_at ?? null,
      last_error: string(source.last_error),
    });
  }

  rows.sort((a, b) =>
    a.id.localeCompare(b.id),
  );

  return {
    counts,
    rows,
  };
}

function normalizeDomain(source) {
  let domain = string(source.domain)
    .trim()
    .toLowerCase();

  if (!domain && source.url) {
    try {
      domain = new URL(source.url)
        .hostname.toLowerCase();
    } catch {
      return "";
    }
  }

  return domain.replace(/^www\./, "");
}

export function summarizeChart(rawTrends) {
  const trends = boundedArray(
    rawTrends,
    MAX_TRENDS,
    "trends",
  );

  const publishers = new Map();
  const categories = new Map();
  const seenSlugs = new Set();

  const rows = [];

  let validRanks = true;
  let missingProvenance = 0;
  let wikipediaOnly = 0;

  for (let index = 0; index < trends.length; index++) {
    const trend = trends[index];

    if (
      trend === null ||
      typeof trend !== "object"
    ) {
      throw new Error("invalid trend entry");
    }

    const slug = string(trend.slug);

    if (!slug || seenSlugs.has(slug)) {
      throw new Error(
        `missing or duplicate trend slug: ${slug}`,
      );
    }

    seenSlugs.add(slug);

    if (trend.rank !== index + 1) {
      validRanks = false;
    }

    const category = string(
      trend.category,
      "UNKNOWN",
    );

    categories.set(
      category,
      (categories.get(category) ?? 0) + 1,
    );

    const sources = boundedArray(
      trend.sources ?? [],
      MAX_SOURCES,
      `trend ${slug} sources`,
    );

    // Count a publisher at most once per trend.
    // Multiple RSS sections from the same domain
    // must not inflate publisher contribution.
    const domains = new Set();

    for (const source of sources) {
      const domain = normalizeDomain(source);

      if (domain) {
        domains.add(domain);
      }
    }

    if (domains.size === 0) {
      missingProvenance++;
    }

    if (
      domains.size > 0 &&
      [...domains].every(
        (domain) =>
          domain === "wikipedia.org" ||
          domain.endsWith(".wikipedia.org") ||
          domain === "wikimedia.org" ||
          domain.endsWith(".wikimedia.org"),
      )
    ) {
      wikipediaOnly++;
    }

    for (const domain of domains) {
      publishers.set(
        domain,
        (publishers.get(domain) ?? 0) + 1,
      );
    }

    rows.push({
      rank: trend.rank,
      slug,
      name: string(trend.name),
      category,
      publishers: [...domains].sort(),
      discovery_channels: [...new Set(boundedArray(
        trend.provenance?.discovery_channels ?? [], MAX_SOURCES, "discovery channels",
      ).map(value => string(value).trim().toLowerCase()).filter(Boolean))].sort(),
      platforms: [...new Set(boundedArray(
        trend.provenance?.platforms ?? [], MAX_SOURCES, "platforms",
      ).map(value => string(value).trim()).filter(Boolean))].sort(),
    });
  }

  return {
    trend_count: trends.length,
    valid_ranks: validRanks,
    missing_provenance: missingProvenance,
    wikipedia_only: wikipediaOnly,
    distinct_publishers: publishers.size,

    publishers: [...publishers.entries()]
      .map(([domain, trendsTouched]) => ({
        domain,
        trends_touched: trendsTouched,
      }))
      .sort(
        (a, b) =>
          b.trends_touched -
            a.trends_touched ||
          a.domain.localeCompare(b.domain),
      ),

    categories: [...categories.entries()]
      .map(([category, count]) => ({
        category,
        count,
      }))
      .sort(
        (a, b) =>
          b.count - a.count ||
          a.category.localeCompare(b.category),
      ),

    trends: rows,
  };
}

export function buildAudit({
  ready,
  streams,
  trends,
  now = Date.now(),
}) {
  if (ready?.ok !== true) {
    throw new Error("production is not ready");
  }

  if (ready.database !== "ready") {
    throw new Error("production database is not ready");
  }

  const runtime = streams?.data;

  if (!runtime) {
    throw new Error(
      "missing stream health payload",
    );
  }

  const scanner = runtime.scanner ?? {};
  const jetstream = runtime.jetstream ?? {};

  const sourceAudit = summarizeSources(
    runtime.sources,
    now,
  );

  const chartAudit = summarizeChart(
    trends?.data,
  );

  return {
    audited_at: new Date(now).toISOString(),

    release: string(
      ready.release,
      "unknown",
    ),

    commit: string(
      ready.commit,
      "unknown",
    ),

    scanner: {
      enabled: scanner.enabled === true,
      running: scanner.running === true,
      last_success_at:
        scanner.last_success_at ?? null,
      signals: integer(scanner.signals),
      clusters: integer(scanner.clusters),
      trends: integer(scanner.trends),
    },

    jetstream: {
      enabled: jetstream.enabled === true,
      connected: jetstream.connected === true,
      last_event_at:
        jetstream.last_event_at ?? null,
      events_observed: integer(
        jetstream.events_observed,
      ),
      signals_produced: integer(
        jetstream.signals_produced,
      ),
      checkpoint_failures: integer(
        jetstream.checkpoint_failures,
      ),
    },

    sources: sourceAudit,
    chart: chartAudit,

    limitations: [
      "Runtime source counters are process-local.",
      "Requests may reach different Fly machines.",
      "Publisher appearances are not discovery-channel attribution.",
      "Chart categories are existing classifications, not validated culture labels.",
      "This audit does not establish detection recall or precision.",
    ],
  };
}

export function renderAudit(report) {
  const counts = report.sources.counts;

  const lines = [
    "Trendinary source fleet audit",
    `Audited: ${report.audited_at}`,
    `Release: ${report.release}`,
    `Commit: ${report.commit}`,
    "",
    "SOURCE FLEET",
    `Configured: ${counts.total}`,
    `Enabled: ${counts.enabled}`,
    `Disabled: ${counts.disabled}`,
    `Attempted: ${counts.attempted}`,
    `Succeeded: ${counts.succeeded}`,
    `Producing signals: ${counts.producing}`,
    `Healthy: ${counts.healthy}`,
    `Healthy but empty: ${counts["healthy-empty"]}`,
    `Failing: ${counts.failing}`,
    `Stale: ${counts.stale}`,
    `Scheduled: ${counts.scheduled}`,
    `Never attempted: ${counts["never-attempted"]}`,
    `Never succeeded: ${counts["never-succeeded"]}`,
    `In flight: ${counts["in-flight"]}`,
    "",
    "SOURCE DETAILS",
  ];

  for (const row of report.sources.rows) {
    lines.push(
      [
        row.id,
        row.state,
        `attempts=${row.attempts}`,
        `successes=${row.successes}`,
        `signals=${row.signals_produced}`,
        `cached=${row.cached_signals}`,
      ].join(" | "),
    );
  }

  lines.push(
    "",
    "CURRENT CHART",
    `Trends: ${report.chart.trend_count}`,
    `Sequential ranks: ${report.chart.valid_ranks}`,
    `Distinct publishers: ${report.chart.distinct_publishers}`,
    `Missing provenance: ${report.chart.missing_provenance}`,
    `Wikipedia-only trends: ${report.chart.wikipedia_only}`,
    "",
    "PUBLISHER APPEARANCES",
  );

  for (const publisher of report.chart.publishers) {
    lines.push(
      `${publisher.domain}: ${publisher.trends_touched}`,
    );
  }

  lines.push("", "CATEGORY DISTRIBUTION");

  for (const category of report.chart.categories) {
    lines.push(
      `${category.category}: ${category.count}`,
    );
  }

  lines.push("", "LIMITATIONS");

  for (const limitation of report.limitations) {
    lines.push(`- ${limitation}`);
  }

  return lines.join("\n");
}

export async function runAudit({
  baseURL = DEFAULT_BASE_URL,
  fetchImpl = globalThis.fetch,
  now = Date.now(),
} = {}) {
  const base = new URL(baseURL);

  if (
    base.protocol !== "https:" &&
    !(
      base.protocol === "http:" &&
      [
        "localhost",
        "127.0.0.1",
        "[::1]",
      ].includes(base.hostname)
    )
  ) {
    throw new Error(
      "audit requires HTTPS or a local test server",
    );
  }

  const get = (path) =>
    fetchJSON(new URL(path, base), {
      fetchImpl,
    });

  // Fetch sequentially. Avoid additional concurrent
  // requests against the resource-constrained origin.
  const ready = await get("/api/v1/readyz");

  const streams = await get(
    "/api/v1/health/streams",
  );

  const trends = await get("/api/v1/trends");

  return buildAudit({
    ready,
    streams,
    trends,
    now,
  });
}

async function main() {
  const args = process.argv.slice(2);

  const json = args.includes("--json");

  const positional = args.filter(
    (arg) => arg !== "--json",
  );

  if (positional.length > 1) {
    throw new Error(
      "usage: node scripts/audit-sources.mjs [base-url] [--json]",
    );
  }

  const report = await runAudit({
    baseURL:
      positional[0] ??
      process.env.TRENDINARY_BASE_URL ??
      DEFAULT_BASE_URL,
  });

  console.log(
    json
      ? JSON.stringify(report, null, 2)
      : renderAudit(report),
  );
}

if (
  process.argv[1] &&
  import.meta.url ===
    pathToFileURL(process.argv[1]).href
) {
  main().catch((error) => {
    console.error(
      `source audit failed: ${error.message}`,
    );

    process.exitCode = 1;
  });
}
