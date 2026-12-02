---
title: Resilience
weight: 13
---

## Options

Every request goes through one transport that applies the same resilience options as the other client packages in this family. Set them with options (the PHP package uses camelCase names for the same options).

```go
client, err := rdw.New(
	rdw.WithMaxRetries(2),
	rdw.WithRetryDelay(200*time.Millisecond),
	rdw.WithRequestDelay(500*time.Millisecond),
	rdw.WithRequestDelayJitter(250*time.Millisecond),
	rdw.WithMaxRequestsPerWindow(100),
)
```

| Option | Default | Meaning |
|---|---|---|
| `WithRequestTimeout` | `10s` | Per-request timeout (the shared `request_timeout_seconds` option), must be greater than 0. |
| `WithMaxRetries` | `0` | Retries on transport errors and HTTP `403`, `429` and `5xx`. `0` means a single attempt. |
| `WithRetryDelay` | `200ms` | Base backoff, doubled per attempt with 25% jitter. `0` disables the backoff. |
| `WithDefaultHeaders` | empty | Headers merged over `Accept`, `User-Agent` and `X-App-Token`. |
| `WithClock` | system clock | `rdw.Clock` with `Sleep(ctx, d)` and `Now()`. Use `rdwtest.FakeClock` in tests. |
| `WithRand` | `math/rand/v2` | Source of the jitter. Inject a fixed one to make tests deterministic. |
| `WithRequestDelay` | `0` | Delay between operations, never before the first one. |
| `WithRequestDelayJitter` | `0` | Random extra delay (0 to this value) added to the request delay. |
| `WithMaxRequestsPerWindow` | `0` | Requests allowed before `ResetStats()` must be called. `0` means unlimited. |
| `WithProxyURL` | none | Proxy for the default transport: `http://`, `https://` or `socks5://`. |
| `WithTransport` | `net/http` | Custom `rdw.Transport`. It must not follow redirects itself. |

Invalid values make `rdw.New` and `rdw.NewSocrataClient` return an error matching `rdw.ErrInvalidConfig` (and `rdw.ErrClient`).

## Behaviour

- Retries use exponential backoff: `RetryDelay * 2^(attempt - 1)` with 25% jitter, never negative. A `403` also clears the session cookies before the retry.
- On `429` and `503` a `Retry-After` header (seconds or HTTP date) is honoured when it is larger than the computed backoff, capped at 60 seconds.
- Redirects (`301`, `302`, `303`, `307`, `308`) are followed by the client up to 5 times, the retry counter restarts per hop. A missing `Location` header or more than 5 redirects returns a `KindClient` error. Custom transports must not follow redirects themselves.
- Cookies from `Set-Cookie` are replayed on later requests, an empty value deletes the cookie, `ResetSession()` clears them.
- Status mapping: `200` is a success, `204` returns an empty result, `410` returns `ErrGone`, `404` returns `ErrNotFound`, `429` returns `ErrRateLimit` only once the retries are exhausted (with `RetryAfter`), anything else returns `ErrHTTP`.
- Exceeding `WithMaxRequestsPerWindow` returns a `KindClient` error telling you to call `ResetStats()`.
- Malformed JSON stays `ErrInvalidResponse`.
- Cancelling the context aborts the retries, delays and backoff sleeps immediately with the wrapped context error.

## Stats

`Stats()` (on `*rdw.Client` and `*rdw.SocrataClient`) returns a copy with `Requests`, `Successes`, `Failures` (transport errors and HTTP `5xx`), `ContentFailures` (other HTTP `4xx`), `Retries`, `SessionResets`, `LastRequestAt` (the zero `time.Time` when there was none) and `TotalSleep`. `ResetStats()` resets them. Both are safe for concurrent use.
