# Release process

Trendinary uses feature → dev → release tag → main. Publishing a release and deploying it are separate operations.

## Branch roles

- Feature and fix branches start from green dev and return through PRs targeting dev. Require exact-head CI and branch-flow checks before merging.
- Release tags must point to commits reachable from dev. Promote dev to main only through a release PR when the exact dev head has a matching version tag, as enforced by branch flow.
- Never push directly to main or move a published release tag.

## Preparing and publishing a release

1. Confirm dev CI is green.
2. Prepare VERSION, package.json, package-lock.json and the dated CHANGELOG.md release section on a feature branch.
3. Merge the preparation PR into dev after required checks pass.
4. Create an annotated vX.Y.Z tag at the verified release commit on dev and push the tag.
5. The Release workflow verifies tag ancestry, checks Fly Turso secret names, runs a read-only Goose migration plan inside a temporary Fly Machine, then runs security, supply-chain, metadata, Go lockfile, local, libSQL and browser release gates before publishing the GitHub Release.
6. Review the migration plan and release evidence. Publication does not apply migrations or deploy production.

## Production prerequisites

Fly is stateless; durable state lives in the existing Turso database. Goose owns schema evolution through migrations/*.sql. See [database migrations](migrations.md).

Fly runtime requires TURSO_DATABASE_URL and TURSO_AUTH_TOKEN. GitHub's production environment needs FLY_API_TOKEN for Fly orchestration and CLOUDFLARE_API_TOKEN and CLOUDFLARE_DEFAULT_ACCOUNT_ID for edge deployment. Never print secret values or recreate the database as part of compute recovery.

## Production recovery and deployment

If the public smoke check fails, first collect read-only evidence:

```bash
fly status -a trendinary --all
fly machine list -a trendinary
fly releases -a trendinary --image
fly secrets list -a trendinary
fly checks list -a trendinary
fly logs -a trendinary --no-tail
```

Zero machines means there is no existing compute for auto-start to recover. min_machines_running is not a machine creation policy. Investigate deletion, scaling, billing and platform events; do not assume a cause from a TLS timeout. Preserve existing Turso data and verify recovery availability and staged credential validity. A Fly release number is not a GitHub application version; verify image provenance before any image-based recovery.

Production changes require explicit owner approval. Review the Goose plan, confirm the intended published tag and database compatibility, and confirm no other production operation is running. The Deploy production workflow is manually dispatchable; it verifies the published tag, checks Fly secrets, applies Goose migrations, deploys the Fly origin with release and commit metadata, deploys Cloudflare and runs the public smoke suite. Approval must cover all these steps, not only the origin.

After approval only, dispatch Deploy production with the published tag (for example v0.6.6). Select the reviewed workflow revision, not an arbitrary older branch. Do not use an unverified image or bypass the security gates to restore service. Never run a destructive reset as a recovery shortcut.

After deployment, confirm a running app Machine and passing Fly checks, verify origin healthz and readyz, then require the full public smoke suite to pass with the expected release and commit. Record evidence in the production incident before closing it. If a gate fails, stop promotion, inspect the failing step and fix it through the normal PR process; do not blindly roll back across incompatible schema changes.

## Schema safety

Use additive, backward-compatible migrations first; defer destructive contraction until separately reviewed and old application versions are retired. Review the production plan before applying any migration. Normal application startup never owns schema changes. The explicit db reset command is destructive and is not part of production recovery.

## Release record

A published release requires matching Git tag, GitHub Release, VERSION, package.json and changelog. A healthy production release additionally requires successful deployment and full public smoke verification. Main promotion follows the repository branch-flow gate and must not be treated as deployment authorization.
