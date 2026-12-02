# rdw-opendata

[![CI](https://github.com/NiekNijland/rdw-opendata-go/actions/workflows/ci.yml/badge.svg)](https://github.com/NiekNijland/rdw-opendata-go/actions/workflows/ci.yml)

A typed Go client for the [RDW Open Data](https://opendata.rdw.nl) `Voertuigen` datasets. It avoids magic Dutch field strings: every dataset has generated field constants with English names, every row hydrates into a typed record, and dates are `time.Time` values at midnight UTC.

This is the Go port of [NiekNijland/rdw-opendata-rust](https://github.com/NiekNijland/rdw-opendata-rust) and [nieknijland/rdw-opendata-php](https://github.com/NiekNijland/rdw-opendata-php).

## Installation

Requires Go 1.24 or newer. The module is not tagged yet, so use the main branch:

```sh
go get github.com/NiekNijland/rdw-opendata-go@main
```

The package name is `rdw`:

```go
import rdw "github.com/NiekNijland/rdw-opendata-go"
```

## Quick start

```go
package main

import (
	"context"
	"fmt"
	"log"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func main() {
	client, err := rdw.New()
	if err != nil {
		log.Fatal(err)
	}

	vehicles, err := client.RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldCommercialName, "POLO").
		WhereEq(rdw.RegisteredVehicleFieldCanBeTransferred, true).
		OrderBy(rdw.RegisteredVehicleFieldRegistrationDate, rdw.Desc).
		Limit(10).
		Get(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	for _, vehicle := range vehicles {
		fmt.Println(*vehicle.LicensePlate, *vehicle.Brand, *vehicle.CommercialName)
		fmt.Println("  registered:", vehicle.RegistrationDate)
		fmt.Println("  apk:", vehicle.ApkExpiryDate)
	}
}
```

Record fields are pointers: `nil` means RDW had no (usable) value. Check before you dereference.

## Configuration

```go
client, err := rdw.New(
	rdw.WithAppToken("YOUR_SOCRATA_APP_TOKEN"),
	rdw.WithUserAgent("your-app/1.0"),
	rdw.WithRequestTimeout(10*time.Second),
)
```

Retries, backoff, request delays, a request window, a proxy and `client.Stats()` are configured the same way; see [docs/resilience.md](docs/resilience.md). HTTP 429 is retried first and becomes an `rdw.ErrRateLimit` error (with the `Retry-After` delay available through `rdw.RetryAfter`) only when the retries are exhausted. 404 and 410 become `rdw.ErrNotFound` and `rdw.ErrGone`, any other non-2xx response becomes `rdw.ErrHTTP`. The defaults make a single attempt.

## Highlights

- **Immutable, fluent query builder** generic over the record and field types: `WhereEq`, `WhereIn`, `WhereBetween`, `WhereAny`, `WhereNot`, `Search`, `Select`, `GroupBy`, aggregates, `HavingRaw`, `OrderBy`, `Limit`, `Offset`, plus raw SoQL escape hatches.
- **Typed records and fields** for all ten `Voertuigen` datasets, generated from curated overrides.
- **Execution**: `Get`, `First`, `Exists`, `Pluck`, lazy `Iterate` (an `iter.Seq2`) and raw `GetProjection`.
- **Relations** between datasets such as `FuelsFor(vehicle)`, with composite keys.
- **Typed errors** matching `errors.Is` sentinels, and a `Transport` interface so tests inject fakes.
- **`rdwtest.FakeRdw`** for your own tests.
- **Schema introspection** with value vocabularies, for dynamic consumers.
- Every method takes a `context.Context`; cancellation aborts retries and sleeps immediately.

## Documentation

Full documentation lives in [docs/](docs/introduction.md):

- [Introduction](docs/introduction.md)
- [Installation and setup](docs/installation-and-setup.md)
- [Usage and supported datasets](docs/usage.md)
- [Query builder](docs/query-builder.md)
- [Relations](docs/relations.md)
- [Cookbook](docs/cookbook.md)
- [Errors](docs/errors.md)
- [Resilience](docs/resilience.md)
- [Schema introspection](docs/schema-introspection.md)
- [Schema regeneration](docs/schema-regeneration.md)
- [Testing](docs/testing.md)

## Testing

```sh
scripts/check.sh            # mod, fmt, vet, lint, tests, govulncheck, typos
FULL=1 scripts/check.sh     # adds the 85% coverage gate
go test -tags live ./...    # also talks to the live RDW API
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for what has changed recently.

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
