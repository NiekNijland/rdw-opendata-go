---
title: Usage
weight: 4
---

Create a `*rdw.Client` and call one method per dataset. Each returns a typed [`QueryBuilder`](query-builder.md).

```go
client, err := rdw.New()
if err != nil {
	return err
}

vehicle, found, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldLicensePlate, "6ZNS30").
	First(ctx)
if err != nil {
	return err
}

if found {
	fmt.Println("registered:", vehicle.RegistrationDate)
	fmt.Println("apk:", vehicle.ApkExpiryDate)
}
```

## Supported datasets

| Method on `*rdw.Client` | RDW dataset id | Record | Field type |
|---|---|---|---|
| `RegisteredVehicles()` | `m9d7-ebf2` | `RegisteredVehicle` | `RegisteredVehicleField` |
| `RegisteredVehicleFuels()` | `8ys7-d773` | `RegisteredVehicleFuel` | `RegisteredVehicleFuelField` |
| `RegisteredVehicleAxles()` | `3huj-srit` | `RegisteredVehicleAxle` | `RegisteredVehicleAxleField` |
| `RegisteredVehicleBodyworks()` | `vezc-m2t6` | `RegisteredVehicleBodywork` | `RegisteredVehicleBodyworkField` |
| `RegisteredVehicleBodyworkSpecifications()` | `jhie-znh9` | `RegisteredVehicleBodyworkSpecification` | `RegisteredVehicleBodyworkSpecificationField` |
| `RegisteredVehicleClasses()` | `kmfi-hrps` | `RegisteredVehicleClass` | `RegisteredVehicleClassField` |
| `RegisteredVehicleSubcategories()` | `2ba7-embk` | `RegisteredVehicleSubcategory` | `RegisteredVehicleSubcategoryField` |
| `RegisteredVehicleSpecialFeatures()` | `7ug8-2dtt` | `RegisteredVehicleSpecialFeature` | `RegisteredVehicleSpecialFeatureField` |
| `RegisteredVehicleTrackSets()` | `3xwf-ince` | `RegisteredVehicleTrackSet` | `RegisteredVehicleTrackSetField` |
| `OdometerJudgementExplanations()` | `jqs4-4kvw` | `OdometerJudgementExplanation` | `OdometerJudgementExplanationField` |

Field constants are named `<Record>Field<Name>`, for example `rdw.RegisteredVehicleFieldCommercialName`. Every record has a matching query alias, for example `rdw.RegisteredVehicleQuery`, which is handy in `WhereAny` callbacks.

## Records

Every record field is a pointer. Missing, empty or uncastable values are `nil`, so an unexpected value never crashes hydration.

| RDW type | Go type |
|---|---|
| text | `*string` |
| integer | `*int64` |
| decimal | `*string` (kept as text, no precision loss) |
| `Ja` / `Nee` | `*bool` |
| calendar date | `*time.Time` at midnight UTC |

The zero value of a record has every field `nil`, so tests can build records with only the fields they need.

## Raw access

To bypass the typed builder, for ad-hoc queries or the metadata document RDW publishes:

```go
rows, err := client.RawRows(ctx, rdw.DatasetRegisteredVehicles, rdw.NewSoQLParams(
	rdw.Pair{Name: "$where", Value: "kenteken = 'AB12CD'"},
	rdw.Pair{Name: "$select", Value: "kenteken, merk, handelsbenaming"},
))

metadata, err := client.RawMetadata(ctx, rdw.DatasetRegisteredVehicles)
```

Rows are `rdw.Row` (a `map[string]any`) whose numbers are `json.Number`, so no precision is lost before you cast them with the `data` package.

## Resilience

Retries, backoff, request delays, a request window, a proxy and request statistics are configured with options. See [resilience](resilience.md).
