// Test-only. One isolated RunWithSourcesV2 invocation per call.
// Input is the fixed fixture's existing slog output, never production logs.
import assert from 'node:assert/strict';

export function summarize(records, limit) {
  assert(Number.isSafeInteger(limit) && limit > 0);
  const counts = { discovered: 0, eligible: 0, shortlisted: 0, scored: 0, finalized: 0, published: 0 };
  const excluded = { eligibility: 0, shortlist: 0, publishLimit: 0 };
  const failed = { identity: 0, scoring: 0, snapshot: 0 };
  const degraded = { calibration: 0, evidence: 0, membership: 0, decoration: 0 };
  let active, selected = false, clustered = false, returned = false, published = false;
  let persisted = false, charted = false, publishing, attempted = 0, identities = 0, scoredAttempts = 0;
  const number = n => {
    assert(Number.isSafeInteger(n) && n >= 0, 'missing or invalid count');
    return n;
  };
  for (const e of records) {
    assert(!returned, 'mixed generations');
    if (e.msg === 'scanner pipeline returned') {
      assert.equal(e.context_error, null, 'cancelled generation');
      returned = true;
      continue;
    }
    if (e.msg === 'scanner stage started') {
      assert(!active && !published && typeof e.stage === 'string', 'overlapping stages');
      active = e.stage;
      if (active === 'signal-persistence') {
        assert(!persisted && selected);
        assert.equal(number(e.candidates), counts.scored);
      }
      if (active === 'publish-chart') {
        assert(charted);
        publishing = number(e.trends);
      }
      continue;
    }
    assert.equal(e.msg, 'scanner stage finished');
    assert(active && active === e.stage, 'unmatched stage');
    active = undefined;
    const success = () => {
      assert.equal(typeof e.success, 'boolean');
      return e.success;
    };
    switch (e.stage) {
      case 'clustering':
        assert(!clustered);
        clustered = true;
        counts.discovered = number(e.clusters);
        break;
      case 'candidate-selection':
        assert(clustered && !selected);
        selected = true;
        counts.eligible = number(e.eligible_candidates);
        counts.shortlisted = number(e.shortlist);
        assert(counts.discovered >= counts.eligible && counts.eligible >= counts.shortlisted);
        excluded.eligibility = counts.discovered - counts.eligible;
        excluded.shortlist = counts.eligible - counts.shortlisted;
        break;
      case 'identity-resolution':
        assert(selected && !persisted);
        identities++;
        if (!success()) failed.identity++;
        break;
      case 'scoring':
        assert(selected && !persisted);
        scoredAttempts++;
        if (success()) counts.scored++;
        else failed.scoring++;
        break;
      case 'signal-persistence':
        persisted = true;
        break;
      case 'chart-persistence':
        assert(persisted && !charted);
        charted = true;
        break;
      case 'calibration': if (!success()) degraded.calibration++; break;
      case 'rolling-evidence': if (!success()) degraded.evidence++; break;
      case 'membership-persistence': if (!success()) degraded.membership++; break;
      case 'trend-decoration': if (!success()) degraded.decoration++; break;
      case 'snapshot-persistence':
        assert(persisted && !charted && counts.finalized < limit);
        attempted++;
        if (success()) counts.finalized++;
        else failed.snapshot++;
        break;
      case 'publish-chart':
        published = true;
        counts.published = publishing;
        break;
    }
  }
  // Incomplete scans, batch failures and cancellations cannot establish rank exclusions.
  assert(returned && !active && selected, 'incomplete generation');
  assert.equal(identities, counts.shortlisted);
  assert.equal(scoredAttempts, identities - failed.identity);
  assert.equal(published, counts.shortlisted > 0);
  assert(counts.finalized <= limit && attempted <= counts.scored);
  assert.equal(counts.published, counts.finalized);
  if (attempted < counts.scored) {
    assert.equal(counts.finalized, limit, 'unexplained finalization gap');
    excluded.publishLimit = counts.scored - attempted;
  }
  return { counts, excluded, failed, degraded };
}
