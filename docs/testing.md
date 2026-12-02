---
title: Testing
weight: 11
---

## Faking RDW in your own tests

Import the `rdwtest` package:

```go
import "github.com/NiekNijland/rdw-opendata-go/rdwtest"
```

`rdwtest.FakeRdw` is a drop-in `*rdw.Client`: it embeds one, and runs the real query builder and hydrator against seeded rows, so no HTTP is made. Seed raw Socrata rows (RDW field keys) per dataset. Query parameters are recorded for assertions but do not filter the returned rows, so seed exactly what the call should see.

```go
fake := rdwtest.NewFakeRdw().
	WithRegisteredVehicles(rdw.Row{
		"kenteken":        "AB123C",
		"merk":            "HONDA",
		"handelsbenaming": "CBR600RR",
		"cilinderinhoud":  "599",
	}).
	WithRegisteredVehicleFuels(rdw.Row{"kenteken": "AB123C", "nettomaximumvermogen": "88"})

record, found, err := fake.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "HONDA").
	First(ctx)
// *record.LicensePlate == "AB123C", *record.EngineDisplacement == 599

// Simulate a transient failure, then recover.
fake.FailWith(rdw.DatasetRegisteredVehicles)
_, err = fake.RegisteredVehicles().Get(ctx) // an HTTP 500 error
fake.ClearFailure(rdw.DatasetRegisteredVehicles)

// Assert on what was requested.
requests := fake.RecordedRequests()
// requests[0].Dataset == "m9d7-ebf2"
```

`FailWithError` simulates a specific error, for example `rdw.NewRateLimitError(5*time.Second, true, "")`. For a custom HTTP stack, `rdwtest.FakeTransport` is the underlying `rdw.Transport`, and `rdwtest.FakeClock` records the sleeps the client asks for instead of waiting:

```go
clock := rdwtest.NewFakeClock()
client, err := rdw.New(rdw.WithTransport(transport), rdw.WithClock(clock), rdw.WithMaxRetries(2))
// ... run the code under test ...
sleeps := clock.SleepCalls() // []time.Duration, one entry per backoff or delay
```

## Testing this module

Run the full gate from the module directory:

```sh
scripts/check.sh
FULL=1 scripts/check.sh   # adds the 85% coverage gate
```

That runs, in order: `go mod tidy -diff`, `golangci-lint fmt --diff`, `go vet`, `golangci-lint run`, `go build`, `go test -race -shuffle=on -count=1`, `govulncheck` and `typos`.

The default suite is fully offline apart from a few loopback `httptest` servers that exercise the real `net/http` transport. It ports the Rust crate's integration suite, driving the client with an injected `rdw.Transport` fake and an `rdwtest.FakeClock`, so the resilience tests assert exact sleep sequences. Fixtures live in `testdata/`. The parsers have fuzz targets:

```sh
go test -fuzz=FuzzCast -fuzztime=30s ./data
```

Tests that talk to the live API sit behind the `live` build tag:

```sh
go test -tags live ./...
```

Check the minimum supported Go version by building and testing with a Go 1.24 toolchain, as CI does.
