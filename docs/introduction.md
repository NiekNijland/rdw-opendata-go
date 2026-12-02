---
title: Introduction
weight: 1
---

A typed Go client for the [RDW Open Data](https://opendata.rdw.nl) `Voertuigen` (vehicles) datasets, served by Socrata.

- Never type a Dutch field string: every dataset has generated field constants with English names.
- Every row hydrates into a typed record. Dates are `time.Time` at midnight UTC and `Ja`/`Nee` indicators are `bool`.
- An immutable, fluent SoQL query builder that is generic over the record and field types.
- Typed errors, including rate limiting with the `Retry-After` delay.
- Typed relations between datasets, and fakes for your own tests in the `rdwtest` package.

```go
client, err := rdw.New()
if err != nil {
	return err
}

vehicles, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldCommercialName, "POLO").
	WhereEq(rdw.RegisteredVehicleFieldCanBeTransferred, true).
	OrderBy(rdw.RegisteredVehicleFieldRegistrationDate, rdw.Desc).
	Limit(10).
	Get(ctx)
if err != nil {
	return err
}

for _, vehicle := range vehicles {
	fmt.Println(*vehicle.LicensePlate, *vehicle.Brand, *vehicle.CommercialName)
}
```

This is the Go port of [NiekNijland/rdw-opendata-rust](https://github.com/NiekNijland/rdw-opendata-rust) and [nieknijland/rdw-opendata-php](https://github.com/NiekNijland/rdw-opendata-php).

Continue with [installation](installation-and-setup.md) and [usage](usage.md).
