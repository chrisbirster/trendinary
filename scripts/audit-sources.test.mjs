import test from "node:test";
import assert from "node:assert/strict";

import {
  MAX_RESPONSE_BYTES,
  classifySource,
  summarizeSources,
  summarizeChart,
  buildAudit,
  renderAudit,
  fetchJSON,
  runAudit,
} from "./audit-sources.mjs";

const NOW = Date.parse(
  "2026-12-05T18:00:00Z",
);

const MINUTE_NS = 60 * 1_000_000_000;

function source(overrides = {}) {
  return {
    id: "test-source",
    name: "Test source",
    kind: "rss",
    policy: "official-rss",
    enabled: true,
    cadence: 15 * MINUTE_NS,
    attempts: 2,
    successes: 2,
    failures: 0,
    signals_produced: 40,
    cached_signals: 20,
    last_success_at:
      "2026-12-05T17:55:00Z",
    ...overrides,
  };
}

function trend(overrides = {}) {
  return {
    rank: 1,
    slug: "test-trend",
    name: "Test trend",
    category: "INTERNET",
    sources: [
      {
        name: "Test Publisher",
        domain: "example.com",
      },
    ],
    ...overrides,
  };
}

test("healthy source is recognized", () => {
  assert.equal(
    classifySource(source(), NOW),
    "healthy",
  );
});

test("disabled sources are not classified as failing", () => {
  assert.equal(
    classifySource(
      source({
        enabled: false,
        failures: 5,
        last_error: "old failure",
      }),
      NOW,
    ),
    "disabled",
  );
});

test("never attempted differs from scheduled", () => {
  assert.equal(
    classifySource(
      source({
        attempts: 0,
        successes: 0,
        last_success_at: null,
      }),
      NOW,
    ),
    "never-attempted",
  );

  assert.equal(
    classifySource(
      source({
        attempts: 0,
        successes: 0,
        last_success_at: null,
        next_run_at:
          "2026-12-05T18:05:00Z",
      }),
      NOW,
    ),
    "scheduled",
  );
});

test("active source is reported in flight", () => {
  assert.equal(
    classifySource(
      source({
        attempts: 1,
        successes: 0,
        in_flight: true,
      }),
      NOW,
    ),
    "in-flight",
  );
});

test("failed source is not considered healthy", () => {
  assert.equal(
    classifySource(
      source({
        failures: 1,
        last_error: "HTTP 503",
      }),
      NOW,
    ),
    "failing",
  );
});

test("source staleness uses its own cadence", () => {
  const old = source({
    cadence: 15 * MINUTE_NS,
    last_success_at:
      "2026-12-05T16:00:00Z",
  });

  assert.equal(
    classifySource(old, NOW),
    "stale",
  );

  assert.equal(
    classifySource(
      {
        ...old,
        cadence: 6 * 60 * MINUTE_NS,
      },
      NOW,
    ),
    "healthy",
  );
});

test("stream freshness is limited to ten minutes", () => {
  assert.equal(
    classifySource(
      source({
        kind: "stream",
        cadence: 0,
        last_success_at:
          "2026-12-05T17:45:00Z",
      }),
      NOW,
    ),
    "stale",
  );
});

test("healthy source can produce zero signals", () => {
  assert.equal(
    classifySource(
      source({
        signals_produced: 0,
        cached_signals: 0,
      }),
      NOW,
    ),
    "healthy-empty",
  );
});

test("Go zero timestamps do not count as success", () => {
  assert.equal(
    classifySource(
      source({
        last_success_at:
          "0001-01-01T00:00:00Z",
      }),
      NOW,
    ),
    "never-succeeded",
  );
});

test("source totals exclude disabled sources from active counts", () => {
  const result = summarizeSources(
    [
      source({
        id: "active",
      }),
      source({
        id: "disabled",
        enabled: false,
      }),
      source({
        id: "empty",
        signals_produced: 0,
        cached_signals: 0,
      }),
    ],
    NOW,
  );

  assert.equal(result.counts.total, 3);
  assert.equal(result.counts.enabled, 2);
  assert.equal(result.counts.disabled, 1);
  assert.equal(result.counts.attempted, 2);
  assert.equal(result.counts.succeeded, 2);
  assert.equal(result.counts.producing, 1);
  assert.equal(result.counts.healthy, 1);
  assert.equal(
    result.counts["healthy-empty"],
    1,
  );
});

test("duplicate source IDs are rejected", () => {
  assert.throws(
    () =>
      summarizeSources(
        [source(), source()],
        NOW,
      ),
    /duplicate source ID/,
  );
});

test("source row count is bounded", () => {
  const sources = Array.from(
    { length: 513 },
    (_, i) =>
      source({
        id: `source-${i}`,
      }),
  );

  assert.throws(
    () => summarizeSources(sources, NOW),
    /maximum length/,
  );
});

test("publisher appears at most once per trend", () => {
  const result = summarizeChart([
    trend({
      sources: [
        {
          domain: "example.com",
        },
        {
          domain: "www.example.com",
        },
        {
          domain: "another.example",
        },
      ],
    }),
    trend({
      rank: 2,
      slug: "another-trend",
      sources: [
        {
          domain: "example.com",
        },
      ],
    }),
  ]);

  assert.equal(result.trend_count, 2);

  assert.equal(
    result.distinct_publishers,
    2,
  );

  assert.deepEqual(
    result.publishers[0],
    {
      domain: "example.com",
      trends_touched: 2,
    },
  );

  assert.equal(result.valid_ranks, true);
});

test("publisher URL supplies missing domain", () => {
  const result = summarizeChart([
    trend({
      sources: [
        {
          url: "https://example.com/article",
        },
      ],
    }),
  ]);

  assert.deepEqual(
    result.publishers,
    [
      {
        domain: "example.com",
        trends_touched: 1,
      },
    ],
  );
});

test("Wikipedia-only trends are identified", () => {
  const result = summarizeChart([
    trend({
      sources: [
        {
          domain: "en.wikipedia.org",
        },
      ],
    }),
  ]);

  assert.equal(result.wikipedia_only, 1);
});

test("missing publisher provenance is identified", () => {
  const result = summarizeChart([
    trend({
      sources: [],
    }),
  ]);

  assert.equal(
    result.missing_provenance,
    1,
  );
});

test("incorrect chart ranks are reported", () => {
  const result = summarizeChart([
    trend({ rank: 2 }),
  ]);

  assert.equal(result.valid_ranks, false);
});

test("duplicate trend slugs are rejected", () => {
  assert.throws(
    () =>
      summarizeChart([
        trend(),
        trend({ rank: 2 }),
      ]),
    /duplicate trend slug/,
  );
});

test("chart length is bounded to twenty trends", () => {
  const trends = Array.from(
    { length: 21 },
    (_, i) =>
      trend({
        rank: i + 1,
        slug: `trend-${i}`,
      }),
  );

  assert.throws(
    () => summarizeChart(trends),
    /maximum length/,
  );
});

test("audit retains runtime identity and limitations", () => {
  const report = buildAudit({
    ready: {
      ok: true,
      database: "ready",
      release: "v0.6.9",
      commit: "727ea1b",
    },
    streams: {
      data: {
        scanner: {
          enabled: true,
          signals: 61,
          clusters: 25,
          trends: 20,
        },
        jetstream: {
          enabled: true,
          connected: true,
          events_observed: 150_000,
        },
        sources: [source()],
      },
    },
    trends: {
      data: [trend()],
    },
    now: NOW,
  });

  assert.equal(
    report.release,
    "v0.6.9",
  );

  assert.equal(
    report.jetstream.events_observed,
    150_000,
  );

  assert.equal(
    report.sources.counts.healthy,
    1,
  );

  assert.ok(
    report.limitations.some(
      (value) =>
        value.includes("process-local"),
    ),
  );

  const rendered = renderAudit(report);

  assert.match(
    rendered,
    /SOURCE FLEET/,
  );

  assert.match(
    rendered,
    /PUBLISHER APPEARANCES/,
  );
});

test("audit rejects unready production", () => {
  assert.throws(
    () =>
      buildAudit({
        ready: {
          ok: false,
        },
      }),
    /not ready/,
  );
});

test("audit rejects non-ready database", () => {
  assert.throws(
    () =>
      buildAudit({
        ready: {
          ok: true,
          database: "not_ready",
        },
      }),
    /database is not ready/,
  );
});

test("bounded JSON reader accepts normal response", async () => {
  const result = await fetchJSON(
    "https://example.com/test",
    {
      maxBytes: 128,
      fetchImpl: async () =>
        new Response(
          JSON.stringify({
            ok: true,
          }),
        ),
    },
  );

  assert.deepEqual(result, {
    ok: true,
  });
});

test("oversized Content-Length is rejected before reading", async () => {
  await assert.rejects(
    fetchJSON(
      "https://example.com/test",
      {
        maxBytes: 64,
        fetchImpl: async () =>
          new Response("{}", {
            headers: {
              "content-length": "1000000",
            },
          }),
      },
    ),
    /byte budget/,
  );
});

test("oversized streaming response is rejected", async () => {
  let cancelled = false;

  const body = new ReadableStream({
    start(controller) {
      controller.enqueue(
        new Uint8Array(32),
      );

      controller.enqueue(
        new Uint8Array(33),
      );
    },

    cancel() {
      cancelled = true;
    },
  });

  await assert.rejects(
    fetchJSON(
      "https://example.com/test",
      {
        maxBytes: 64,
        fetchImpl: async () =>
          new Response(body),
      },
    ),
    /byte budget/,
  );

  assert.equal(cancelled, true);
});

test("response budget cannot be increased above two MiB", async () => {
  await assert.rejects(
    fetchJSON(
      "https://example.com/test",
      {
        maxBytes:
          MAX_RESPONSE_BYTES + 1,
      },
    ),
    /invalid response byte budget/,
  );
});

test("non-success HTTP response fails audit", async () => {
  await assert.rejects(
    fetchJSON(
      "https://example.com/test",
      {
        fetchImpl: async () =>
          new Response(
            "unavailable",
            { status: 503 },
          ),
      },
    ),
    /HTTP 503/,
  );
});

test("invalid JSON fails without inventing results", async () => {
  await assert.rejects(
    fetchJSON(
      "https://example.com/test",
      {
        fetchImpl: async () =>
          new Response("not-json"),
      },
    ),
    SyntaxError,
  );
});

test("audit fetches endpoints sequentially", async () => {
  const calls = [];

  const fixtures = {
    "/api/v1/readyz": {
      ok: true,
      database: "ready",
      release: "v0.6.9",
      commit: "727ea1b",
    },

    "/api/v1/health/streams": {
      data: {
        scanner: {
          enabled: true,
        },
        jetstream: {
          connected: true,
        },
        sources: [source()],
      },
    },

    "/api/v1/trends": {
      data: [trend()],
    },
  };

  const report = await runAudit({
    baseURL: "https://example.com",
    now: NOW,

    fetchImpl: async (url) => {
      const path = new URL(url).pathname;

      calls.push(path);

      return new Response(
        JSON.stringify(fixtures[path]),
      );
    },
  });

  assert.deepEqual(calls, [
    "/api/v1/readyz",
    "/api/v1/health/streams",
    "/api/v1/trends",
  ]);

  assert.equal(
    report.chart.trend_count,
    1,
  );
});

test("insecure remote audit URLs are rejected", async () => {
  await assert.rejects(
    runAudit({
      baseURL: "http://example.com",
    }),
    /requires HTTPS/,
  );
});
