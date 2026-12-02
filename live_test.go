//go:build live

package rdw_test

import (
	"context"
	"fmt"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func liveClient(t *testing.T) *rdw.Client {
	t.Helper()

	client, err := rdw.New()
	if err != nil {
		t.Fatal(err)
	}

	return client
}

func TestLiveFetchesARegisteredVehicleByLicensePlate(t *testing.T) {
	t.Parallel()

	_, found, err := liveClient(t).RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldLicensePlate, "6ZNS30").
		First(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, found, true)
}

func TestLiveCountsRegisteredVehiclesWithAnAggregateProjection(t *testing.T) {
	t.Parallel()

	rows, err := liveClient(t).RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldBrand, "VOLKSWAGEN").
		CountAll("n").
		GetProjection(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(rows), 1)

	if _, ok := rows[0]["n"]; !ok {
		t.Fatal("row has no n column")
	}
}

func TestLiveFetchesDatasetMetadata(t *testing.T) {
	t.Parallel()

	metadata, err := liveClient(t).RawMetadata(context.Background(), rdw.DatasetRegisteredVehicles)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, fmt.Sprint(metadata["id"]), "m9d7-ebf2")
}
