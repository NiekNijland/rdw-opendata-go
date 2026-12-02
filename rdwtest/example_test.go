package rdwtest_test

import (
	"context"
	"fmt"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/rdwtest"
)

func ExampleFakeRdw() {
	fake := rdwtest.NewFakeRdw().WithRegisteredVehicles(
		rdw.Row{"kenteken": "AB123C", "merk": "HONDA", "handelsbenaming": "CBR600RR"},
	)

	ctx := context.Background()

	record, found, err := fake.RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldBrand, "HONDA").
		First(ctx)
	if err != nil || !found {
		fmt.Println("no vehicle", err)

		return
	}

	fmt.Println(*record.LicensePlate, *record.CommercialName)

	fake.FailWith(rdw.DatasetRegisteredVehicles)

	_, err = fake.RegisteredVehicles().Get(ctx)
	fmt.Println(err)

	fake.ClearFailure(rdw.DatasetRegisteredVehicles)
	fmt.Println(fake.RecordedRequests()[0].Dataset)

	// Output:
	// AB123C CBR600RR
	// RDW returned HTTP 500.
	// m9d7-ebf2
}
