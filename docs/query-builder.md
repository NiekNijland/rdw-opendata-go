---
title: Query builder
weight: 5
---

`rdw.QueryBuilder[R, F]` is a fluent SoQL builder bound to one dataset and generic over its record type `R` and field type `F`, so `client.RegisteredVehicles().First(ctx)` returns an `rdw.RegisteredVehicle`.

The builder is immutable: every method returns a modified copy. You can share a partially built query across functions and goroutines safely.

```go
from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)

builder := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereIn(rdw.RegisteredVehicleFieldVehicleType, "Personenauto", "Bedrijfsauto").
	WhereBetween(rdw.RegisteredVehicleFieldFirstAdmissionDate, from, to).
	Select(
		rdw.RegisteredVehicleFieldLicensePlate,
		rdw.RegisteredVehicleFieldBrand,
		rdw.RegisteredVehicleFieldCommercialName,
	).
	OrderBy(rdw.RegisteredVehicleFieldRegistrationDate, rdw.Desc).
	Limit(25)

vehicles, err := builder.Get(ctx)
first, found, err := builder.First(ctx)
any, err := builder.Exists(ctx)
plates, err := builder.Pluck(ctx, rdw.RegisteredVehicleFieldLicensePlate)
```

## Typed fields

Every field argument is a constant of the dataset's generated field type: `RegisteredVehicleField`, `RegisteredVehicleFuelField`, and so on. The variant names map to the RDW key, so `rdw.RegisteredVehicleFieldCommercialName` is `handelsbenaming`.

The builder's field type decides which constants it accepts, so using a field from another dataset does not compile:

```go
// compile error: cannot use RegisteredVehicleFuelFieldFuelDescription as RegisteredVehicleField
client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFuelFieldFuelDescription, "Benzine")
```

## Values

`WhereEq`, `WhereOp`, `WhereIn`, `WhereNotIn`, `WhereBetween` and `WhereNotBetween` take `any` values: a `string`, a `bool`, any integer or float kind, or a `time.Time`. Anything else, `nil` included, is remembered as an `rdw.ErrInvalidQuery` error (see [invalid arguments](#invalid-arguments)). Pass a typed slice to the variadic methods with `rdw.Values`:

```go
plates := []string{"AB-12-CD", "XY-34-ZW"}
query := client.RegisteredVehicles().WhereIn(rdw.RegisteredVehicleFieldLicensePlate, rdw.Values(plates)...)
```

## Where predicates

| Method | Emits | Notes |
|---|---|---|
| `WhereEq(field, value)` | `field = value` | Booleans become `'Ja'`/`'Nee'` on indicator fields. |
| `WhereOp(field, operator, value)` | `field op value` | `rdw.Operator` is one of `=`, `!=`, `<>`, `<`, `<=`, `>`, `>=`, `LIKE`, `NOT LIKE`. `rdw.ParseOperator` rejects anything else. |
| `WhereIn(field, values...)` | `field IN (...)` | Rejects an empty list. |
| `WhereNotIn(field, values...)` | `field NOT IN (...)` | |
| `WhereNull(field)` / `WhereNotNull(field)` | `field IS [NOT] NULL` | |
| `WhereBetween(field, min, max)` | `field BETWEEN x AND y` | Dates become Socrata datetime literals. |
| `WhereNotBetween(field, min, max)` | `field NOT BETWEEN x AND y` | |
| `WhereLike(field, pattern)` | `field LIKE '...'` | SQL `%` wildcards, case-sensitive. |
| `WhereStartsWith(field, prefix)` | `starts_with(field, '...')` | Case-sensitive. |
| `WhereContains(field, substring)` | `contains(field, '...')` | Case-insensitive per Socrata. |
| `WhereAny(func(q) q)` | `(a) OR (b)` | OR group. The callback takes and returns a builder. |
| `WhereNot(func(q) q)` | `NOT ((a) AND (b))` | Combine with `WhereAny` inside for `NOT (a OR b)`. |
| `WhereRaw(expression)` | passes through | Use RDW field keys, not English names. |
| `Search(query)` | sets `$q` | Full-text search. Whitespace tokenized, rows must contain every token. |

There is no `nil` value to pass to `WhereEq`, so a comparison against null cannot be written by accident. Use `WhereNull`.

## Selection, ordering, pagination

| Method | Emits | Notes |
|---|---|---|
| `Select(fields...)` | `$select` | Chained calls accumulate. Repeating a field is idempotent. |
| `SelectRaw(expr)` / `SelectRawAs(expr, alias)` | appends to `$select` | Aliases must match `[A-Za-z_][A-Za-z0-9_]*`. |
| `GroupBy(fields...)` | `$group` | Idempotent for the same field. |
| `GroupByRaw(expr)` | appends to `$group` | For example `date_trunc_ym(datum_eerste_toelating_dt)`. |
| `OrderBy(field, direction)` | `$order` | `rdw.Asc` or `rdw.Desc`. |
| `OrderByRaw(expr)` | appends to `$order` | For example `n DESC`. |
| `Limit(n)` | `$limit` | Must be at least 1. |
| `Offset(n)` | `$offset` | |

## Aggregates and projections

Combine these with `GroupBy` and `GetProjection`:

```go
top, err := client.RegisteredVehicles().
	Select(rdw.RegisteredVehicleFieldBrand).
	CountAll("n").
	Min(rdw.RegisteredVehicleFieldSeatCount, "min_seats").
	Max(rdw.RegisteredVehicleFieldSeatCount, "max_seats").
	GroupBy(rdw.RegisteredVehicleFieldBrand).
	HavingRaw("count(*) > 100000").
	OrderByRaw("n DESC").
	Limit(5).
	GetProjection(ctx)
```

| Method | Emits |
|---|---|
| `CountAll(alias)` / `Count(field, alias)` | `count(*)` / `count(field)` |
| `CountDistinct(field, alias)` | `count(distinct field)` |
| `Sum`, `Avg`, `Min`, `Max` `(field, alias)` | `sum(field)`, ... |
| `Distinct()` | prepends `distinct ` to `$select`. Requires a select. |
| `HavingRaw(expr)` | sets `$having` |

## Executing the query

Every execution method takes a `context.Context` first.

| Method | Returns | Notes |
|---|---|---|
| `Get(ctx)` | `[]R` | One page, hydrated. |
| `First(ctx)` | `(R, bool, error)` | Adds `$limit=1`. The bool reports whether a row matched. |
| `Exists(ctx)` | `(bool, error)` | Single-row probe, skips hydration. |
| `Pluck(ctx, field)` | `[]data.FieldValue` | One column's values, cast like the records. |
| `Iterate(ctx, pageSize)` | `iter.Seq2[R, error]` | Pages lazily. An outer `Limit` is a hard ceiling. |
| `GetProjection(ctx)` | `[]rdw.Row` | Raw rows for aggregate and grouped queries. |
| `ToSoQLParams()` | `(rdw.SoQLParams, error)` | The exact `$select`/`$where`/... that will be sent. |

## Invalid arguments

Builder methods keep the chain going and never panic. The first invalid argument (an empty `WhereIn` list, a bad alias, a zero limit, `Distinct()` without a select, an unsupported value type) is remembered and returned by `ToSoQLParams` and by every method that executes the query, as an error matching `rdw.ErrInvalidQuery`. No request is made.

## Booleans

Fields backed by RDW's `Ja`/`Nee` text values are `bool` in records and in where clauses:

```go
params, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldCanBeTransferred, true).
	WhereEq(rdw.RegisteredVehicleFieldHasOpenRecall, false).
	ToSoQLParams()

where, _ := params.Get("$where")
// (tenaamstellen_mogelijk = 'Ja') AND (openstaande_terugroepactie_indicator = 'Nee')
```

## Dates

Calendar-date fields hydrate to `time.Time` at midnight UTC. Any `time.Time` you pass is normalized to UTC and serialized as a Socrata datetime literal:

```go
from := time.Date(1991, 1, 1, 0, 0, 0, 0, time.UTC)
amsterdam := time.Date(1992, 1, 1, 1, 0, 0, 0, time.FixedZone("CET", 3600))

params, err := client.RegisteredVehicles().
	WhereOp(rdw.RegisteredVehicleFieldFirstAdmissionDate, rdw.OperatorGreaterThanOrEqual, from).
	WhereOp(rdw.RegisteredVehicleFieldFirstAdmissionDate, rdw.OperatorLessThan, amsterdam).
	ToSoQLParams()

where, _ := params.Get("$where")
// (datum_eerste_toelating_dt >= '1991-01-01T00:00:00.000') AND (datum_eerste_toelating_dt < '1992-01-01T00:00:00.000')
```

## Raw SoQL escape hatch

For expressions the typed API does not model, such as `date_extract`, `lower`, geospatial predicates or `CASE`, fall back to `WhereRaw`, `SelectRaw`, `OrderByRaw` and `HavingRaw`. Raw fragments take RDW field keys, not English names:

```go
rows, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	WhereRaw("date_extract_y(datum_eerste_toelating_dt) = 2020").
	GetProjection(ctx)
```

## Pagination

`Get` issues one request and returns one page. For large result sets use `Iterate`, which pages internally and yields hydrated records lazily as an `iter.Seq2`:

```go
vehicles := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
	Iterate(ctx, 1000)

for vehicle, err := range vehicles {
	if err != nil {
		return err
	}

	fmt.Println(vehicle.LicensePlate)
}
```

A failing request yields one error and ends the sequence; breaking out of the loop stops fetching. `rdw.TryCollect` drains a sequence into a slice and stops at the first error. An outer `Limit(n)` is respected as a hard ceiling and an outer `Offset(n)` as the start of the window.
