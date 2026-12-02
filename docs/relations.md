---
title: Relations
weight: 6
---

A registered vehicle is the entry point for every other dataset. Relations return pre-filtered query builders, so you can chain more filters before hitting the API:

```go
vehicle, found, err := client.RegisteredVehicles().
	WhereEq(rdw.RegisteredVehicleFieldLicensePlate, "6ZNS30").
	First(ctx)
if err != nil || !found {
	return err
}

relations := client.Relations()

fuels, err := relations.FuelsFor(vehicle)               // *rdw.RegisteredVehicleFuelQuery
axles, err := relations.AxlesFor(vehicle)
bodyworks, err := relations.BodyworksFor(vehicle)
subcategories, err := relations.SubcategoriesFor(vehicle)
specials, err := relations.SpecialFeaturesFor(vehicle)
trackSets, err := relations.TrackSetsFor(vehicle)
judgement, err := relations.OdometerJudgementFor(vehicle)

rows, err := fuels.Get(ctx)

// Composite key: bodywork to bodywork specifications and vehicle classes.
bodyworkRecords, err := bodyworks.Get(ctx)
if len(bodyworkRecords) > 0 {
	specifications, err := relations.SpecificationsFor(bodyworkRecords[0])
	vehicleClasses, err := relations.VehicleClassesFor(bodyworkRecords[0])
}
```

Each method returns the builder and an error. Relations fail with an error matching `rdw.ErrMissingRelationKey` when a required join key is missing, `nil` or blank on the source record. That prevents accidentally querying "everything where kenteken is null".

```go
_, err := client.Relations().FuelsFor(rdw.RegisteredVehicle{})

errors.Is(err, rdw.ErrMissingRelationKey) // true
// Cannot resolve relation: source record property "license_plate" is missing.
```
