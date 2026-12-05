# API stability

Trendinary's public HTTP API is versioned under `/api/v1`. The machine-readable contract is `docs/openapi.yaml` (OpenAPI 3.1).

## Compatibility promise for v1

Within `/api/v1` we keep existing paths, methods, parameters and response fields working. Allowed without a new major version:

- Adding new endpoints.
- Adding optional request parameters.
- Adding new response fields. Clients must ignore fields they do not know.
- Adding new values to open string fields such as `category` and provenance platform names.

Not allowed without `/api/v2`:

- Removing or renaming a field, path or parameter.
- Changing a field's type or meaning.
- Making an optional parameter required.

## How the contract is enforced

Offline contract tests in `internal/httpapi` (`TestOpenAPI...`) check that the spec is valid and that handler responses match it. They run in CI on every pull request.

## Out of scope

Admin and integration endpoints are authenticated, not part of the public promise, and may change between releases.
