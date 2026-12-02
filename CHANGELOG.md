# Changelog

All notable changes to `rdw-opendata-go` will be documented in this file.

## Unreleased

### Added

- Initial Go port of [NiekNijland/rdw-opendata-rust](https://github.com/NiekNijland/rdw-opendata-rust) 0.1.0 and [nieknijland/rdw-opendata-php](https://github.com/NiekNijland/rdw-opendata-php) v0.5.0: typed records and field types for the ten RDW `Voertuigen` datasets, an immutable generic SoQL `QueryBuilder`, `Relations`, typed `*Error` with `errors.Is` sentinels, schema introspection, a `Transport` seam with a `net/http` default, and the `rdwtest` package with `FakeRdw`, `FakeTransport` and `FakeClock`.
- Shared resilience transport: functional options `WithMaxRetries`, `WithRetryDelay`, `WithDefaultHeaders`, `WithRequestDelay`, `WithRequestDelayJitter`, `WithMaxRequestsPerWindow` and `WithProxyURL`, a `Clock` interface, exponential backoff with jitter, `Retry-After` handling, client-side redirects, session cookies and `Stats` via `Stats()` / `ResetStats()` / `ResetSession()`. HTTP 429 is retried first and surfaces as `ErrRateLimit` only when retries are exhausted. Defaults keep a single attempt.
- `tools/generate` code generator that renders the field types and records from `schema/*.json`.
