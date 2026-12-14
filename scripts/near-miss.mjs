// Offline rehearsal only. Pin exact bytes independently of the submitted file.
// Do not replace this with a hash supplied alongside an untrusted batch.
import { createHash, randomInt, randomUUID } from 'node:crypto';

const pin = '499a61f3dec64902a013c3b3de8ed40dbebc4319d8f39011a6a92cda2305c244';
const summaries = new Map([
  ['books', 'Book clubs wrap mystery reads and invite readers to choose by a three-word clue.'],
  ['garden', 'Gardeners trade balcony planting maps and compare how seedlings fit in small spaces.'],
  ['drawing', 'Illustrators sketch the same street from memory and reveal the original view.'],
  ['coffee', 'Home cooks freeze coffee cubes and compare how they melt in iced drinks.'],
  ['dance', 'Dance groups pass a short footwork sequence along by adding one step each.'],
  ['lunch', 'Lunch makers pack a meal in one colour and invite others to try another colour.'],
  ['repair', 'Repair groups show a torn sleeve before and after a contrasting stitch repair.'],
]);
function check(ok) {
  if (!ok) throw Error('Invalid offline review');
}
function parse(bytes, limit) {
  check(typeof bytes === 'string' && Buffer.byteLength(bytes) <= limit);
  try { return JSON.parse(bytes); } catch { throw Error('Invalid offline review'); }
}
function tally() {
  return { selected: 0, unusable: 0, shown: 0, useful: 0, no: 0, unsure: 0, abstain: 0, decided: 0 };
}

export function prepare(bytes) {
  const scans = parse(bytes, 32768);
  check(Array.isArray(scans) && scans.length === 2);
  const generations = new Set(), used = new Set(), mapping = new Map();
  const cards = [], pairs = [];
  let failures = 0, reserves = 0, scored = 0;
  for (const scan of scans) {
    const { generation, cutoff, rows, published } = scan ?? {};
    check(generation && !generations.has(generation) && Number.isSafeInteger(cutoff));
    generations.add(generation);
    check(scan.complete === true && scan.successful === true &&
      Array.isArray(rows) && rows.length === scan.scored && rows.length <= 25 &&
      Array.isArray(published) && published.length === 20);
    const winners = [], overflow = [], ids = new Set(), slugs = new Set();
    let last;
    for (const row of rows) {
      check(row && row.generation === generation && row.cutoff === cutoff && row.eligible === true);
      check(row.id && !ids.has(row.id) && row.slug && !slugs.has(row.slug));
      ids.add(row.id);
      slugs.add(row.slug);
      check(Number.isInteger(row.score) && row.score >= 0 && row.score <= 100);
      check(!last || last.score > row.score || (last.score === row.score && last.slug < row.slug));
      last = row;
      scored++;
      if (winners.length === 20) {
        check(row.outcome === 'reserve');
        overflow.push(row);
      } else if (row.outcome === 'snapshot-failure') {
        failures++;
      } else {
        check(row.outcome === 'published' && published[winners.length] === row.id);
        winners.push(row);
      }
    }
    check(winners.length === 20 && overflow.length >= 2);
    reserves += overflow.length;
    // Pair by distance from the capacity boundary. Never backfill a missing card.
    for (const distance of [0, 1]) {
      const pair = {};
      pairs.push(pair);
      for (const [arm, row] of [['control', winners[19-distance]], ['reserve', overflow[distance]]]) {
        const summary = summaries.get(row.topic);
        if (!summary) continue;
        check(!used.has(summary));
        used.add(summary);
        const id = randomUUID();
        check(!mapping.has(id));
        mapping.set(id, { pair, arm });
        cards.push(Object.freeze({ id, summary }));
      }
    }
  }
  check(createHash('sha256').update(bytes).digest('hex') === pin);
  for (let i = cards.length - 1; i > 0; i--) {
    const j = randomInt(i + 1);
    [cards[i], cards[j]] = [cards[j], cards[i]];
  }

  // The operator retains this closure. Give the reviewer only serialized cards.
  let closed = false;
  function finish(labelBytes) {
    check(!closed);
    const labels = parse(labelBytes, 8192);
    check(Array.isArray(labels) && labels.length === mapping.size);
    const seen = new Set();
    for (const item of labels) {
      check(item && Object.keys(item).length === 2 && mapping.has(item.id) && !seen.has(item.id));
      check(['useful', 'no', 'unsure', 'abstain'].includes(item.label));
      seen.add(item.id);
    }
    closed = true;
    for (const { id, label } of labels) {
      const { pair, arm } = mapping.get(id);
      pair[arm] = label;
    }
    mapping.clear();
    const counts = { control: tally(), reserve: tally() };
    const paired = { selected: pairs.length, decided: 0, both: 0, neither: 0,
      controlOnly: 0, reserveOnly: 0, unresolved: 0 };
    for (const pair of pairs) {
      for (const arm of ['control', 'reserve']) {
        const t = counts[arm], label = pair[arm];
        t.selected++;
        if (!label) { t.unusable++; continue; }
        t.shown++;
        t[label]++;
        if (label === 'useful' || label === 'no') t.decided++;
      }
      if (![pair.control, pair.reserve].every(x => x === 'useful' || x === 'no')) {
        paired.unresolved++;
        continue;
      }
      paired.decided++;
      if (pair.control === pair.reserve) paired[pair.control === 'useful' ? 'both' : 'neither']++;
      else paired[pair.control === 'useful' ? 'controlOnly' : 'reserveOnly']++;
    }
    return { synthetic: true, scans: scans.length, scored, published: scans.length * 20,
      snapshotFailures: failures, reserves, ...counts, paired };
  }
  return { cards: Object.freeze(cards), finish };
}
