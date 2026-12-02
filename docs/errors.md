---
title: Errors
weight: 8
---

Every fallible call returns an error that is, or wraps, an `*rdw.Error`. Use `errors.Is` with a sentinel for control flow, or `errors.As` to read the details:

| Sentinel | `Kind` | Raised when |
|---|---|---|
| `ErrHTTP` | `KindHTTP` | A non-2xx response other than 404, 410 and 429, after retries. |
| `ErrNotFound` | `KindNotFound` | HTTP 404. Also matches `KindGone`. |
| `ErrGone` | `KindGone` | HTTP 410. |
| `ErrClient` | `KindClient` | Invalid configuration, redirect problems or the request window limit. `Code` is `0` unless a response caused it. |
| `ErrInvalidConfig` | `KindClient` | An invalid option. Such an error is also an `ErrClient`. |
| `ErrRateLimit` | `KindRateLimit` | HTTP 429 after the retries are exhausted. `RetryAfter` is parsed from the `Retry-After` header, as seconds or an HTTP date. |
| `ErrTransport` | `KindTransport` | No response at all: DNS, TLS, timeout. `Code` is `0` and `Unwrap` returns the cause. |
| `ErrInvalidResponse` | `KindInvalidResponse` | Malformed JSON, or a scalar, an object where a list was expected, and so on. |
| `ErrDatasetNotFound` | `KindDatasetIDNotFound`, `KindDatasetNameNotFound` | Looking up an unknown dataset. |
| `ErrInvalidQuery` | `KindInvalidQuery` | An argument the query builder cannot encode. See [the query builder](query-builder.md). |
| `ErrInvalidSchema` | `KindInvalidSchema` | A dataset schema or vocabulary is inconsistent. |
| `ErrMissingRelationKey` | `KindMissingRelationKey` | A [relation](relations.md) join key is missing on the source record. |

Helpers: `rdw.IsNotFound`, `rdw.IsGone`, `rdw.IsRateLimit`, `rdw.RetryAfter` and `rdw.StatusCode`, plus `(*rdw.Error).ResponseBody()`. Messages match the PHP and Rust packages. See [resilience](resilience.md) for retries and stats.

Context errors are returned wrapped, not converted: `errors.Is(err, context.Canceled)` and `errors.Is(err, context.DeadlineExceeded)` keep working, and a cancelled context is never retried.

```go
vehicles, err := client.RegisteredVehicles().Get(ctx)

var rdwErr *rdw.Error

switch {
case err == nil:
	fmt.Println(len(vehicles), "vehicles")
case rdw.IsRateLimit(err):
	if delay, ok := rdw.RetryAfter(err); ok {
		time.Sleep(delay)
	}
case errors.As(err, &rdwErr) && rdwErr.Kind == rdw.KindHTTP:
	fmt.Println("RDW answered", rdwErr.Code)
default:
	fmt.Println(err)
}
```
