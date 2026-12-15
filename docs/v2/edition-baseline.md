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
