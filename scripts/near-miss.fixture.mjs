// Fiction only. No reads, clock, scanner imports or stored observations.
export function fictional() {
  return ['morning', 'evening'].map((generation, index) => {
    const cutoff = 3600 + index * 43200;
    const rows = Array.from({ length: 24 }, (_, i) => {
      const id = 'item-' + String(i + 1).padStart(2, '0');
      const topic = i >= 19 && i <= 22 ? [
        ['books', 'garden', 'drawing', 'coffee'],
        ['dance', 'lunch', 'repair', null],
      ][index][i - 19] : null;
      return { generation, cutoff, id, slug: id, eligible: true,
        score: i === 21 ? 80 : 100 - i,
        outcome: i === 18 ? 'snapshot-failure' : i <= 20 ? 'published' : 'reserve',
        topic };
    });
    return { generation, cutoff, complete: true, successful: true, scored: 24,
      published: Array.from({ length: 20 }, (_, i) =>
        'item-' + String(i < 18 ? i + 1 : i + 2).padStart(2, '0')), rows };
  });
}
