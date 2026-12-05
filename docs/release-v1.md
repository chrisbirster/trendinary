# v1.0.0 release checklist

## Candidate flow

1. Publish `v1.0.0-rc.1` from the exact `dev` head after CI is green.
2. Merge `dev` into `main`, then run Deploy production from `dev` with the tag input.
3. Verify production:

   ```bash
   git fetch origin --tags
   bash scripts/verify-production.sh v1.0.0-rc.1 "$(git rev-list -n 1 v1.0.0-rc.1)"
   node scripts/verify-api-compatibility.mjs v0.9.0
   ```

4. Observe at least one scheduled production smoke (every six hours) and Fly memory.
5. A defect found in a candidate is fixed in a new candidate (`rc.2`), never folded silently into `v1.0.0`.

## Stable release

`v1.0.0` repeats the same flow with only release metadata (VERSION, package files, changelog, and the provisional wording in the API policy) changed.

## After v1

Optional work (edge rate limiting, more sources, wider Mastodon coverage) moves to a `v1.1.0` milestone.
