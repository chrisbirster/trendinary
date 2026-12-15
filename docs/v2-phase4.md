# Phase 4 · Acceptance review and published chart checks

Open [/features](https://v2.trendinary.com/features) or run npm --prefix v2 run dev and visit http://127.0.0.1:4173/features. Static staging renders features.html from the branch register. The main edition stays fictional. Cloudflare Pages serves the extensionless path.

Every feature starts pending. Filter by epic or decision, inspect the criterion and tasks, and record what you checked. Approve or deny the feature as a whole. Reopen returns it to pending and keeps the note. Next pending respects filters. A URL fragment such as #05.1 selects the feature only.

The register, including tasks, is public. This is a personal checklist without accounts or shared writes. Decisions and notes live in this browser on this origin. Site data clearing or a private session can erase them. Export JSON periodically and before updates. Restore replaces the local set after confirmation. Versions cover criteria, tasks and other register fields. A mismatched saved review fails closed to a temporary session. Restore rejects incompatible backups. Do not enter secrets. Approval does not change deployment, GitHub, backlog status or evidence requirements.

## Revised branch behavior

The original instructions above describe the previous review version. In the
isolated edition preview, run the loopback server and open /features#05.1.
Review order can filter the original register to A–D, to one package or to
the complete proposed sequence. The register itself is unchanged.

Export a backup first. An older well-formed hash reopens that feature only.
The prior decision and note remain archived under Decision history. Import
checks the entire packet before replacement, preserves earlier local history
and requires confirmation. Incompatible data or a concurrent change can put
the tab in temporary mode. Export immediately and verify the backup in a
separate profile. Local history is not a shared database.

The added revision checks cover the first-minute reader, edition failures,
review history, the scanner baseline, source ledger and a fictional buyer
rehearsal. Branch checks and PR decisions stay separate. Recheck the actual
GitHub revision before acting. No deployment or pilot follows from a click.

## Chart comparison

v2/snapshot.mjs accepts response strings in memory only. inspectChart returns an aggregate count or validation reason. compareCharts requires separate trusted generation, complete flag and UTC cutoff in epoch milliseconds for each side, plus an explicit evaluation clock and maximum age. Compare ordered slug, rank, name, category, score, change, status, confidence tier, reason and started. Only counts, positions and changed field names leave the comparator. Neither source details nor personal data are returned. This is a projection check, not complete API, UI or scanner parity. No fixture supplies proof about real discovery.

The pinned public list schema lacks the scan envelope. Do not infer timestamps from story start or join requests by proximity. Stop if completeness, generation or freshness is missing. Do not perform any polling or storage. A live input and any broader read permissions are separate from this code. See [comparison gates](../v2/PARITY.md).

Run npm test in tests/v2. Run npm run browsers there with the configured Playwright image and reference commit. Verify /features separately after a dashboard upload because the existing automatic smoke checks the homepage only.

## Comparison dashboard

Open [/compare](https://v2.trendinary.com/compare) or choose Compare charts in Feature review. The default fictional example swaps two positions. Choose Same fields, Short chart or Score change to inspect differences. Stale, Incomplete and Mixed scans intentionally withhold differential badges.

Local files are read in the browser. A single public list can populate the control column. A bare list has no matched generation. For a paired offline check each file needs a JSON envelope containing generation (nonempty string), cutoff (UTC epoch milliseconds), complete (true) and response (an object containing the public data array). Metadata must come from the publisher of the same immutable scan. Equal labels supplied by a person are not proof. The illustrative freshness limit is 15 minutes. Switching to Mock clears local rows. File contents and differences are never written into acceptance notes.

The preview disables Live. The singleRead transport is exercised with injected synthetic responses only. It has no timer-based polling, retry or credentials. Production browser access would also require the public API to allow the preview origin. No proxy, production code, permissions or API headers have been changed.

## Revision reviews

The old singular bookmark redirects to /features. The same local feature keys and criteria remain in use. The review queue lists pinned drafts and direct branch checks separately. Revision decisions do not accept related backlog features. Check the current head and CI before review. Retain prior entries when adding revisions to v2/reviews.mjs. History begins with this update and stays on this browser. Backups include history and restore merges it by event ID. Export before switching devices or clearing site data.
