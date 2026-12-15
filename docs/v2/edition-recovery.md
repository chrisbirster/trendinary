# Offline chart recovery rehearsal · 16.2 and 16.5

Use Node 24 on Linux at the repository root.

```sh
node --test --test-reporter=tap scripts/edition-recovery.test.mjs
```

The 14 checks use disposable SQLite files under a new temporary directory
per case. The tests construct all data, start local child processes and
remove their files on completion. No service, real database, schema migration,
source, credentials, alert sender or runtime configuration is involved.
Only the test file creates the three fixture tables. The helper accepts an
already open fixture connection and reproduces a closed set of fictional
rows. The smaller test format cannot decode a live chart.

## What to inspect

| Test | Expected behavior |
| --- | --- |
| Cold start, 20, 3 or zero rows | Two fresh processes read the identical bytes, digest, cutoff and status. Only a complete, explicitly empty edition is quiet. |
| Unsuccessful attempts | An absent shortlist, partial input, invalid or mixed rows, incorrect times and oversized bytes leave a degraded prior edition or no chart. The attempted clock advances independently. |
| Crash before commit | Kill a child after replacing rows or immediately before commit. A new process sees only the previous complete chart. A retry succeeds after lease expiry. |
| Crash after commit | Kill the child after SQLite commits and before the next read. The new generation is complete. The slot cannot be reused. |
| Competing workers | Release two ready processes against one file. One publishes. The other cannot reserve the same slot. A separate test expires a lease, replaces the writer and rejects its old token. |
| Staleness, lock and corruption | Disable hypothetical notifications on gaps. A busy database, missing rows, mixed metadata and a wrong digest hide the chart. Unlocking restores the same snapshot. |
| Duplicate notices | One synthetic reservation per generation survives restart. A different generation or a quiet chart cannot claim it. No actual message exists. |
| Rollback drill | Back up the initial 20-row edition, publish three newer rows, restore the backup in a fresh directory and verify all 20 original rows and their metadata. The newer file remains intact. |

The control row tracks the last attempt and a monotonically increasing
writer token per database. A write transaction checks the token and expiry
before replacing the chart, current snapshot and control status together.
Readers inspect all three in one read transaction. SHA-256 detects changed
bytes but cannot authenticate a backup. A restarted process needs a new
reservation after expiry. The test clock uses a five-second lease, ten-minute
source limit, fifteen-minute fresh limit and one-hour maximum display age.
These values only exercise transitions. They set no live service objectives.

## Measurement and remaining decisions

A Linux run on Node 24.24.0 passed 14 tests with zero skips. Restoring the
copy, starting a process and checking the snapshot took 60.3 ms in one
sample. Zero of 20 baseline rows were missing. One newer edition was
deliberately excluded. Each run reports its own measured time. The test
uses the proposed 15-minute ceiling for this small exercise only.

Keep the restored copy isolated. Before any operational use, agree on
recovery time and acceptable data loss, review the schema, rotate the
writer epoch across restored backups, and reconcile later writes, alerts,
deletions, access and aliases. The exercise does not test the Go cache
swap, Turso replication, backup authenticity, host failure, network
partitions, constrained load, real delivery or rollback of a released binary.
A passing result does not authorize migration, live publication or cutover.
