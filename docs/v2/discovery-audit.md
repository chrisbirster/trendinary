# Discovery denominators · 17.1

The [pinned preview register](https://github.com/chrisbirster/trendinary/blob/cea84ff10a48f60ac6b3d1034bac687bf14cde70/v2/backlog.jsonl#L81)
gives the **cumulative** checkpoint through December 13, 2026. Its 45 observations
comprise 40 reported chart absences and five unknown outcomes. The earlier
30 absences belong to an earlier report. Never add the two checkpoints.
Row-level overlap was not audited. These counts do not identify unique topics or establish any ranking
failure.

The register confirms zero observable leads and does not specify how many
had source visibility assessed. Conditional recall has no denominator and is
**undefined**. Coverage is also undefined. The JSON value `null` preserves
an undefined proportion. Keep this checkpoint fixed when reporting later dates.

Run these commands at the repository root with Node 22.12 or later.

```sh
node --test scripts/discovery-audit.test.mjs
node --input-type=module -e "import {checkpoint} from './scripts/discovery-audit.mjs'; console.log(checkpoint())"
```

## Fictional exercise

`auditFixture` accepts an in-memory synthetic comparison with an explicit
evaluation cutoff and one preselected chart time, both in UTC epoch
milliseconds. The observation clock belongs to each lead. Missing, incomplete
or earlier charts give an unknown outcome. No proximity join fills a gap.

- A positive is an independently verified, evidence-backed lead in scope.
- Visible means the agreed source set could observe it in the comparison window.
- Detected means the scanner recognized it. Chart appearance requires publication.
- Useful is a separate editorial judgment. Any missing assessment is unknown.
- Count one family per exact synthetic key using the earliest observation.
  Exclude conflicting labels and both sides of a possible alias until reviewed.
  Report repeat rows and unresolved families separately.
- Coverage divides visible families by families with assessed visibility.
  Conditional chart recall divides published observable positives by all
  observable positives with known chart outcomes. Report the numerator,
  denominator and unknown counts. A measured zero requires a positive denominator.

Only the aggregate arithmetic and synthetic rules are exercised. There is no
journal reader, real row reconstruction, capture, holdout access or live
evaluation. Independent row verification, family adjudication, source visibility
and matching chart evidence remain unverified.
