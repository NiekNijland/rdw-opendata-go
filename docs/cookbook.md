---
title: Cookbook
weight: 7
---

Worked examples against the live RDW API. The numbers come from a run on `2026-05-16` of the PHP package and are only here to show the result shape.

## Count: how many white VW Ups are insured?

```go
rows, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereEq(rdw.RegisteredVehicleFieldCommercialName, "UP").
	WhereEq(rdw.RegisteredVehicleFieldPrimaryColor, "WIT").
	WhereEq(rdw.RegisteredVehicleFieldIsWamInsured, true).
	CountAll("count").
	GetProjection(ctx)
// rows[0]["count"] == "21084"
```

## Fuzzy model search with an OR group

```go
rows, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereAny(func(q *rdw.RegisteredVehicleQuery) *rdw.RegisteredVehicleQuery {
		return q.WhereStartsWith(rdw.RegisteredVehicleFieldCommercialName, "GTI").
			WhereContains(rdw.RegisteredVehicleFieldCommercialName, "R32")
	}).
	WhereEq(rdw.RegisteredVehicleFieldIsWamInsured, true).
	CountAll("count").
	GetProjection(ctx)
```

`WhereContains` is case-insensitive (Socrata `contains()`), `WhereStartsWith` is case-sensitive (Socrata `starts_with()`). Use `WhereLike` with `%` wildcards for SQL style patterns.

## Date range: VWs first admitted in 2020 to 2024

```go
rows, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereBetween(
		rdw.RegisteredVehicleFieldFirstAdmissionDate,
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	).
	CountAll("count").
	GetProjection(ctx)
// rows[0]["count"] == "348046"
```

## Pluck: every license plate of a model variant

```go
plates, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereEq(rdw.RegisteredVehicleFieldCommercialName, "UP").
	WhereEq(rdw.RegisteredVehicleFieldPrimaryColor, "WIT").
	OrderBy(rdw.RegisteredVehicleFieldLicensePlate, rdw.Asc).
	Limit(5).
	Pluck(ctx, rdw.RegisteredVehicleFieldLicensePlate)
// ["00TKZ5", "00TKZ6", "00TPB4", "00TPL4", "00TTL4"]
```

`Pluck` of a date field returns `data.KindDate` values. The cast goes through the same rules the typed records use.

## Existence probe without hydration

```go
found, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldLicensePlate, "ZZ-ZZ-ZZ").
	Exists(ctx)
// found == false
```

## Full-text search across all string columns

```go
hit, found, err := client.RegisteredVehicles().
	Search("polo gti").
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	Select(rdw.RegisteredVehicleFieldLicensePlate, rdw.RegisteredVehicleFieldCommercialName).
	First(ctx)
```

`$q` is tokenized on whitespace and rows must contain every token. It is slow on big datasets without an app token, so narrow it with a `where` first.

## Debugging: inspect the SoQL the builder will emit

```go
params, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereBetween(
		rdw.RegisteredVehicleFieldFirstAdmissionDate,
		time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
	).
	ToSoQLParams()

where, _ := params.Get("$where")
// (merk = 'VOLKSWAGEN') AND (datum_eerste_toelating_dt BETWEEN '2020-01-01T00:00:00.000' AND '2024-12-31T00:00:00.000')
```

`ToSoQLParams` returns the exact `$select`/`$where`/`$order`/... that will be sent to Socrata, without performing the request.
