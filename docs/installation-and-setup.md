---
title: Installation
weight: 3
---

Requires Go 1.24 or newer. The module is not tagged yet, so fetch the main branch:

```sh
go get github.com/NiekNijland/rdw-opendata-go@main
```

The package name is `rdw`. The module has no dependencies outside the standard library.

```go
import rdw "github.com/NiekNijland/rdw-opendata-go"
```

## Packages

| Package | Contents |
|---|---|
| `rdw` | The client, configuration, errors, stats, transport, clock, query builder, relations, schemas, records and fields. |
| `rdw/data` | Raw `Row` values, `CastType`, `FieldValue` and the cast functions. |
| `rdw/rdwtest` | `FakeRdw`, `FakeTransport` and `FakeClock`. See [testing](testing.md). |

## Configuration

```go
client, err := rdw.New(
	rdw.WithAppToken("YOUR_SOCRATA_APP_TOKEN"),
	rdw.WithUserAgent("your-app/1.0"),
	rdw.WithRequestTimeout(10*time.Second),
)
if err != nil {
	return err
}
```

The app token is optional and raises your Socrata rate limit. `rdw.New` validates the options and returns an error matching `rdw.ErrInvalidConfig` when one is invalid. `client.Config()` returns the configuration in use.

## Custom HTTP

All HTTP goes through the small `rdw.Transport` interface. The default implementation uses `net/http` and never follows redirects itself, because the client does. To plug in your own stack, or a fake, implement the interface and pass it with `rdw.WithTransport`:

```go
type Transport interface {
	Do(ctx context.Context, req *rdw.Request) (*rdw.Response, error)
}
```

Return an error only when no response was received; every non-2xx status is an ordinary `*rdw.Response`.
