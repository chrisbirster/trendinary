import assert from 'node:assert/strict'
import test from 'node:test'
import { auditFixture, checkpoint } from './discovery-audit.mjs'

const lead = (id, changes = {}) => ({
  family: 'fiction-' + id, possibleAlias: null, observedAt: 100,
  positive: 'yes', visible: 'yes', detected: 'yes', onChart: 'yes', useful: 'unknown',
  ...changes
})
const audit = (leads, changes = {}) =>
  auditFixture({ asOf: 300, snapshotAt: 200, complete: true, leads, ...changes })

test('the pinned cumulative checkpoint has no verified denominator or unique count', () => {
  const report = checkpoint()
  assert.equal(report.source, 'cea84ff10a48f60ac6b3d1034bac687bf14cde70/v2/backlog.jsonl#17.1')
  assert.equal(report.through, '2026-12-13')
  assert.equal(report.observations, 45)
  assert.equal(report.reportedAbsent, 40)
  assert.equal(report.unknownOutcome, 5)
  assert.equal(report.reportedPresent, 0)
  assert.equal(report.uniqueTopics, null)
  assert.deepEqual(report.coverage, { numerator: 0, denominator: null, value: null })
  assert.deepEqual(report.conditionalChartRecall, { numerator: 0, denominator: 0, value: null })
})

test('unassessed, uncovered and empty cohorts produce no false chart misses', () => {
  for (const rows of [[], [lead(1, { visible: 'unknown', onChart: 'no' })]]) {
    const report = audit(rows)
    assert.equal(report.coverage.value, null)
    assert.equal(report.conditionalChartRecall.value, null)
  }
  const uncovered = audit([lead(2, { visible: 'no', onChart: 'no' })])
  assert.equal(uncovered.coverage.value, 0)
  assert.equal(uncovered.conditionalChartRecall.value, null)
})

test('only visible positives with known chart outcomes enter conditional recall', () => {
  const report = audit([
    lead(1, { detected: 'unknown' }), lead(2, { onChart: 'no', useful: 'yes' }),
    lead(3, { visible: 'unknown' }), lead(4, { visible: 'no', detected: 'no', onChart: 'no' }),
    lead(5, { onChart: 'unknown' }), lead(6, { positive: 'no' }), lead(7, { positive: 'unknown' })
  ])
  assert.deepEqual(report.coverage, { numerator: 5, denominator: 6, value: 5 / 6 })
  assert.deepEqual(report.conditionalChartRecall, { numerator: 1, denominator: 2, value: 0.5 })
  assert.equal(report.counts.useful.yes, 1)
  assert.equal(report.counts.detected.unknown, 1)
  assert.equal(report.counts.onChart.no, 2)
  assert.equal(audit([lead(8, { onChart: 'no' })]).conditionalChartRecall.value, 0)
})

test('incomplete, missing and pre-observation charts are unknown even with supplied labels', () => {
  for (const changes of [{ complete: false }, { snapshotAt: null, complete: false }, { snapshotAt: 99 }]) {
    const report = audit([lead(1), lead(2, { onChart: 'no' })], changes)
    assert.deepEqual(report.counts.onChart, { yes: 0, no: 0, unknown: 2 })
    assert.equal(report.conditionalChartRecall.denominator, 0)
    assert.equal(report.coverage.value, 1)
  }
})

test('repeats use the first observation and quarantine both possible aliases and conflicting labels', () => {
  const rows = [
    lead(1, { observedAt: 220 }), lead(1), lead(2, { possibleAlias: 'fiction-3' }), lead(3),
    lead(4), lead(4, { onChart: 'no' })
  ]
  const report = audit(rows)
  assert.deepEqual(report, audit([...rows].reverse()))
  assert.equal(report.repeats, 2)
  assert.equal(report.familiesAwaitingReview, 3)
  assert.equal(report.resolvedFamilies, 1)
  assert.deepEqual(report.conditionalChartRecall, { numerator: 1, denominator: 1, value: 1 })
  assert.equal(JSON.stringify(report).includes('fiction-'), false)
})

test('invalid clocks, labels, identifiers, sizes and unexpected fields fail closed', () => {
  for (const changes of [{ snapshotAt: null }, { snapshotAt: 301 }, { asOf: -1 }, { complete: 1 }])
    assert.throws(() => audit([], changes))
  for (const changes of [
    { observedAt: 301 }, { family: 'real' }, { possibleAlias: 'fiction-1' },
    { positive: true }, { useful: 'maybe' }, { text: 'synthetic' }
  ]) assert.throws(() => audit([lead(1, changes)]))
  assert.throws(() => audit(Array(501).fill(lead(1))))
})
