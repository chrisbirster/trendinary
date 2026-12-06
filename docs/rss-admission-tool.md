# RSS admission diagnostic

Run go run ./cmd/rssadmission https://publisher.example/feed from a trusted
operator machine. Never expose this command as a public URL-fetch service:
DNS resolution is not pinned or filtered against private addresses.
Only use independently verified public publisher hostnames.

Two sequential requests maximum, no redirects, 10 seconds each, 25 seconds
overall, 64 KiB robots and 1 MiB decoded feed limit. Uses actual RSS parser,
rejects empty/stale/duplicate/invalid items. The robots check is intentionally
over-conservative: any nonempty Disallow or unknown directive blocks the
probe pending human review. It is not a complete RFC 9309 parser; even a
successful result requires review of actual policy, license, retention and
attribution. No feed is enabled by this command. No content is persisted.
