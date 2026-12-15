// The fixture publisher owns the digest and the source coverage decision.
// This read-only projection has neither raw packet bytes nor an API adapter.
export type Note = Readonly<{
  id: string;
  title: string;
  summary: string;
  generation: string;
  topic: string;
  observed: number;
}>;

export type Card = Readonly<{
  id: string;
  rank: number;
  name: string;
  category: string;
  reason: string;
  limit: string;
  sourceID: string;
  notes: readonly Note[];
  before: number | null;
  after: number | null;
  movement: number | null;
}>;

type Published = Readonly<{
  state: "current" | "quiet" | "degraded" | "stale";
  message: string;
  now: number;
  cutoff: number;
  published: number;
  generation: string;
  digest: string;
  cards: readonly Card[];
}>;

export type Edition = Published | Readonly<{
  state: "unavailable";
  message: string;
  now: number;
  cutoff: null;
  published: null;
  generation: null;
  digest: null;
  cards: readonly [];
}>;

const key = (id: string) => typeof id === "string" && /^[a-z0-9-]{1,64}$/.test(id);
const clock = (ms: number) => Number.isSafeInteger(ms) && ms > 0 && ms <= 8.64e15;
const text = (value: string) => typeof value === "string" && !!value.trim() && value.length <= 320;
const count = (n: number | null) => n === null || (Number.isSafeInteger(n) && n >= 0 && n <= 1e9);

function validRows(v: Published) {
  const topics = new Set<string>();
  const notes = new Set<string>();
  for (const [index, card] of v.cards.entries()) {
    if (!card || card.rank !== index + 1 || !key(card.id) || topics.has(card.id) ||
        ![card.name, card.category, card.reason, card.limit].every(text) ||
        !count(card.before) || !count(card.after) || !Array.isArray(card.notes) ||
        card.notes.length === 0 || card.notes.length > 8) return false;
    topics.add(card.id);
    const expected = card.before && card.after !== null
      ? Math.round((card.after - card.before) * 100 / card.before) : null;
    if (card.movement !== expected) return false;

    let supported = false;
    for (const n of card.notes) {
      if (!n || !key(n.id) || notes.has(n.id) || !text(n.title) || !text(n.summary) ||
          n.topic !== card.id || n.generation !== v.generation ||
          !clock(n.observed) || n.observed > v.cutoff) return false;
      notes.add(n.id);
      if (n.id === card.sourceID && n.summary === card.reason) supported = true;
    }
    if (!supported) return false;
  }
  return true;
}

// Test budgets match the pinned fictional publisher, including the shorter
// source age limit. Neither an attempt nor a render may advance the cutoff.
export function checkedEdition(v: Edition): Published | undefined {
  if (!v || v.state === "unavailable" ||
      !["current", "quiet", "degraded", "stale"].includes(v.state) ||
      !text(v.message) || !key(v.generation) || !v.generation.startsWith("edition-" + v.cutoff + "-") ||
      typeof v.digest !== "string" || !/^[a-f0-9]{64}$/.test(v.digest) ||
      !clock(v.now) || !clock(v.cutoff) || !clock(v.published) ||
      v.cutoff > v.published || v.published > v.now ||
      !Array.isArray(v.cards) || v.cards.length > 20) return;
  const minutes = (v.now - v.cutoff) / 60_000;
  if (minutes > 60 || (minutes > 15 && v.state !== "stale") ||
      (minutes > 10 && (v.state === "current" || v.state === "quiet")) ||
      (v.state === "current" && !v.cards.length) || (v.state === "quiet" && v.cards.length) ||
      !validRows(v)) return;
  return v;
}

export function movement(card: Card, current: boolean) {
  if (!current) return "Last published position · Change unknown";
  const delta = card.movement === null ? "Change unknown" :
    (card.movement > 0 ? "+" : "") + card.movement + "%";
  return (card.before ?? "Unknown") + " → " + (card.after ?? "Unknown") + " hourly mentions · " + delta;
}
