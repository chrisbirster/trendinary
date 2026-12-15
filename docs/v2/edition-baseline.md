# What a successful attempt proves

Offline checks 01–03 for 16.1, 16.2, 04.1 and 05.3. These tests characterize
the existing scanner. They do not change any public route or runtime behavior.

| Dec 14 source reference | Commit |
| --- | --- |
| main, v1.11.1 reference | 8bb6f84086fee157b1a067deb5f767a5886d653b |
| dev, scanner tests and ledger base | 48deb8e43c2b1ce42c2b479dc7162de097427967 |
| v2, fictional presentation base | 4c06438c71ece1db04fa13b50fbc25f0ba73a21c |
| rebuild/now-peep-diagnostic | d03ec144de1df69211ec31748e72db1b55df9a95 |

Run the scanner test in a disposable checkout of this branch with Go 1.27.5,
the pinned module cache and no network. The fixture uses in-memory SQLite.
Do not run the server or any migration, source or release command.

```sh
GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local go test -mod=readonly -count=1 -run '^TestEditionBaseline$' -v ./internal/scanner
node --test scripts/source-ledger.test.mjs
```

| Run | Expected result |
| --- | --- |
| Cold attempt | News-only test input fails eligibility. No new chart. |
| A | One published fixture row. Assert committed time and visible bytes. |
| B | A nonempty discovery with no eligible clusters returns a warning and nil error. A remains unchanged. Entirely empty discovery returns an error and also retains A. |
| C | Scheduled source reuses its batch. A second chart entry can exist while the successful poll count, poll time and original event timestamp stay unchanged. |
| D | Cancel at the scanner clock read before scoring. Neither chart history nor visible rows advance. |

A nil error alone cannot establish publication or fresh evidence. In particular,
a cached source can feed a later successful publication. No notification service
or real UI is invoked by this test. The prototype checks hypothetical display
and alert eligibility separately.

Ledger results on Node v24.24.0 were 7 passed, zero failed or skipped, including
30 fictional time and identity cases. See [source ledger](source-ledger.md).
The original local check could not run Go. The isolated runner results below
supersede that limitation for the pinned fixtures only.

## Operational gates still open

The pinned fly.toml declares a 256 MB VM, GOMEMLIMIT 192MiB, GOMAXPROCS 1,
a 150-second scan timeout, a two-minute configured interval and 20 chart rows.
None of this establishes headroom or measured freshness. Keep archive replay
off. An exact previous compatible artifact, constrained runs, restore and
rollback all remain unverified. Treat main above as a source reference only.
The current package scripts use Goose while older architecture text names
Atlas. Resolve the discrepancy before any future schema or recovery work.

## Offline diagnostic reference

Verified the head of `rebuild/now-peep-diagnostic` as [d03ec14](https://github.com/chrisbirster/trendinary/tree/d03ec144de1df69211ec31748e72db1b55df9a95) on 2026-12-14. Checked Git blob IDs for the 14 diagnostic script and note files, four scanner sources and tests, and `go.mod`. This is a separate checkout from dev. Reproduce from that exact revision in an isolated environment with no production configuration and cached Go 1.27.5 dependencies.

```sh
export GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local GOFLAGS=-mod=readonly
RUN_SCANNER_FIXTURE=0 node --test scripts/near-miss.test.mjs scripts/peep-adapter.test.mjs scripts/peep-capture.test.mjs scripts/peep-reservations.test.mjs scripts/peep-shadow.test.mjs scripts/selection-diagnostic.test.mjs
go test -count=1 -run '^Test(SelectionDiagnosticParity|CaptureProbe(Parity|Skips|Bounds))$' ./internal/scanner
RUN_SCANNER_FIXTURE=1 node --test scripts/peep-adapter.test.mjs scripts/selection-diagnostic.test.mjs
```

| Check | Observed locally |
| --- | --- |
| Six named files on Node v24.24.0 | 77 cases, 75 passed, 0 failed, 2 Go bridges skipped. |
| Four Go tests | Unverified. The installed `/usr/bin/go` is a board game. `go version` returned `Go: Unknown option: version`. The test command exited 1 before compilation with `Go: Unknown option: test`. |
| Explicit bridge retry | 8 cases, 6 Node checks passed again, 2 failed to start the Go tests with the same error. No additional passes. |

For an actual pass require identical serialized scanner results and full charts, matching stage dispositions and backfill, bounded probe behavior, and the blinded projection. The pinned stage fixture expects 30 discovered and eligible, 25 shortlisted and scored, 20 finalized and published. These are fixture expectations. This run gives no scanner parity, release, live coverage or discovery quality evidence.

## Verified offline rerun

[Run 49452098223](https://github.com/chrisbirster/trendinary/actions/runs/49452098223)
checked out baseline `a831b2e804da4295caa6db43d91b29e1d80935ee` alongside
diagnostic `d03ec144de1df69211ec31748e72db1b55df9a95`. Go 1.27.5 and
Node 24.22.3 ran the workflow above with module downloads off during tests.

| Checkout | Verified |
| --- | --- |
| Baseline | gofmt clean, TestEditionBaseline passed, 7 ledger tests passed |
| Diagnostic | All 4 named Go tests passed. All 77 Node tests passed, including both bridges, with zero skips |

Bridge tests repeat scanner exercises. These totals are per suite. They do
not establish live detection quality, restart durability or resource headroom.
See also the [discovery audit](discovery-audit.md) and [independence fixtures](independence.md).

## Offline release checklist · A through E

[Run 49458275179](https://github.com/chrisbirster/trendinary/actions/runs/49458275179)
tested baseline `9e6beef6dece596dd5d46c2be6e01dc160c32aad` derived from
dev `48deb8e43c2b1ce42c2b479dc7162de097427967`. It used the same diagnostic
pin above, UI and API reference `8bb6f84086fee157b1a067deb5f767a5886d653b`
and fictional preview `7f8fba6fe073281e48794a8ea496934ebad788fa`.
Both jobs passed on Ubuntu 24.04 with Go 1.27.5 and Node 24.22.3. Locked
dependencies and Chromium were prepared separately. No source or account
traffic was required during the comparisons.

| Check | Observed | Remaining obligation |
| --- | --- | --- |
| Publication | Go baseline passed. [Reasons](edition-reasons.md) matched across two runs of 30 cases and 35 rows. | The existing scanner can display a stale comparison. Suppression is only in the proposed explanation. |
| Evidence | 55 Node checks passed with zero skips, including the Go independence bridge, 14 recovery cases and 19 safety checks. | Review real permissions, ambiguous origins and source availability. |
| Diagnostic | Four direct Go tests and 77 Node tests passed, zero skips, including both repeated bridges. | No population of real reserves, observable denominator or measured discovery lift. Leave capture off. |
| [Route checks](edition-routes.md) | Three checks passed, zero skipped. Both Go trees passed seven named tests each. Chromium compared 16 browser entries and two negative cases. | Isolated responses only. No actual site, deployed build identity, credentialed flow, edge rewrite or DNS verification. |
| [Reader](solid-reader.md) | Typecheck, five projection checks and 15 browser views passed at the pins above. | Future claim comparison uses a separate pin. Keep the component unmounted until application integration is reviewed. |
| [Resource drill](edition-budget.md) | 30 scans under one CPU and 256 MiB. p95 77.94 ms, peak RSS 35,624 KiB, maximum sampled heap 4,128,288 bytes, 2,790 direct history operations. | Synthetic local input only. No evidence of sustained headroom, live source delays or remote SQL volume. |
| [Recovery](edition-recovery.md) | Restored and read the original 20 rows in 40.6 ms. The intentionally newer edition was excluded. | Actual stored generations, authorized backups, binaries, schema compatibility and target recovery times remain unverified. |
| [Correction and rollback](edition-safety.md) | Synthetic cache, removal and rollback boundaries passed. | Confirm effective ownership, tenant isolation, distributed purge and timed service rollback in an approved environment. |

Treat old and new runs separately. The workflow reruns checks at each new
pin. These counts include overlapping checks. A new run cannot inherit the
previous outcome, especially after a changed fixture or skipped check.
The release decision is **hold**. Source references are not rollback binaries.
No actual migration, database recovery, authenticated traffic, scanner
activation or production smoke check was performed. Confirm compatibility
and rehearse rollback before considering any real cutover.
