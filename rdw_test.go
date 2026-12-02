package rdw_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func TestExposesDatasetRegistryAndConfiguration(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)

	assertEqual(t, len(client.Datasets().All()), 10)
	assertEqual(t, client.Config().BaseURL, rdw.DefaultBaseURL)
	assertEqual(t, len(client.Schemas().All()), 10)
}

func TestConfigReadsThroughTheInjectedSocrataClient(t *testing.T) {
	t.Parallel()

	socrata, err := rdw.NewSocrataClient(rdw.WithAppToken("tok-from-http"))
	if err != nil {
		t.Fatal(err)
	}

	client := rdw.FromSocrataClient(socrata)

	assertEqual(t, client.Config().AppToken, "tok-from-http")

	if client.Socrata() != socrata {
		t.Fatal("Socrata() did not return the injected client")
	}
}

func TestNewRejectsAnInvalidConfiguration(t *testing.T) {
	t.Parallel()

	if _, err := rdw.New(rdw.WithRequestTimeout(0)); err == nil {
		t.Fatal("New accepted a zero timeout")
	}
}

func TestTypedBuilderMethodsBindToTheMatchingDatasetAndRecord(t *testing.T) {
	t.Parallel()

	client, spy := newClient(t, rdw.NewResponse(200, "[]"))
	ctx := context.Background()

	tests := map[rdw.DatasetID]func() error{
		rdw.DatasetRegisteredVehicles: func() error {
			_, err := client.RegisteredVehicles().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleFuels: func() error {
			_, err := client.RegisteredVehicleFuels().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleAxles: func() error {
			_, err := client.RegisteredVehicleAxles().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleBodyworks: func() error {
			_, err := client.RegisteredVehicleBodyworks().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleBodyworkSpecifications: func() error {
			_, err := client.RegisteredVehicleBodyworkSpecifications().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleClasses: func() error {
			_, err := client.RegisteredVehicleClasses().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleSubcategories: func() error {
			_, err := client.RegisteredVehicleSubcategories().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleSpecialFeatures: func() error {
			_, err := client.RegisteredVehicleSpecialFeatures().Get(ctx)

			return err
		},
		rdw.DatasetRegisteredVehicleTrackSets: func() error {
			_, err := client.RegisteredVehicleTrackSets().Get(ctx)

			return err
		},
		rdw.DatasetOdometerJudgementExplanations: func() error {
			_, err := client.OdometerJudgementExplanations().Get(ctx)

			return err
		},
	}

	for _, id := range rdw.DatasetIDs() {
		spy.mu.Lock()
		spy.results = append(spy.results, result{response: rdw.NewResponse(200, "[]")})
		spy.mu.Unlock()

		if err := tests[id](); err != nil {
			t.Fatalf("%s: %v", id, err)
		}

		want := fmt.Sprintf("/resource/%s.json", id)
		if got := spy.last(t).URL(); !strings.HasSuffix(got, want) {
			t.Fatalf("url = %s, want suffix %s", got, want)
		}
	}
}

func TestEveryRecordReportsTheSchemaOfItsDataset(t *testing.T) {
	t.Parallel()

	tests := []struct {
		schema *rdw.DatasetSchema
		record string
		id     rdw.DatasetID
	}{
		{rdw.RegisteredVehicle{}.Schema(), "RegisteredVehicle", rdw.DatasetRegisteredVehicles},
		{rdw.RegisteredVehicleFuel{}.Schema(), "RegisteredVehicleFuel", rdw.DatasetRegisteredVehicleFuels},
		{rdw.RegisteredVehicleAxle{}.Schema(), "RegisteredVehicleAxle", rdw.DatasetRegisteredVehicleAxles},
		{rdw.RegisteredVehicleBodywork{}.Schema(), "RegisteredVehicleBodywork", rdw.DatasetRegisteredVehicleBodyworks},
		{
			rdw.RegisteredVehicleBodyworkSpecification{}.Schema(),
			"RegisteredVehicleBodyworkSpecification",
			rdw.DatasetRegisteredVehicleBodyworkSpecifications,
		},
		{rdw.RegisteredVehicleClass{}.Schema(), "RegisteredVehicleClass", rdw.DatasetRegisteredVehicleClasses},
		{
			rdw.RegisteredVehicleSubcategory{}.Schema(),
			"RegisteredVehicleSubcategory",
			rdw.DatasetRegisteredVehicleSubcategories,
		},
		{
			rdw.RegisteredVehicleSpecialFeature{}.Schema(),
			"RegisteredVehicleSpecialFeature",
			rdw.DatasetRegisteredVehicleSpecialFeatures,
		},
		{rdw.RegisteredVehicleTrackSet{}.Schema(), "RegisteredVehicleTrackSet", rdw.DatasetRegisteredVehicleTrackSets},
		{
			rdw.OdometerJudgementExplanation{}.Schema(),
			"OdometerJudgementExplanation",
			rdw.DatasetOdometerJudgementExplanations,
		},
	}

	for _, test := range tests {
		t.Run(test.record, func(t *testing.T) {
			t.Parallel()

			assertEqual(t, test.schema.Record, test.record)
			assertEqual(t, test.schema.DatasetID, test.id)
			assertEqual(t, rdw.NewSchemaRegistry().Get(test.id), test.schema)
		})
	}
}

func TestRelationsReturnsALoaderBoundToThisClient(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)

	if _, err := client.Relations().FuelsFor(rdw.RegisteredVehicle{}); err == nil {
		t.Fatal("FuelsFor accepted a vehicle without a license plate")
	}
}

func TestRawRowsDelegatesToTheSocrataClient(t *testing.T) {
	t.Parallel()

	client, spy := newClient(t, jsonResponse(`[{"kenteken": "AB-123-C"}]`))

	rows, err := client.RawRows(
		context.Background(),
		rdw.DatasetRegisteredVehicles,
		rdw.NewSoQLParams(rdw.Pair{Name: "kenteken", Value: "AB-123-C"}),
	)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(rows), 1)
	assertEqual(t, fmt.Sprint(rows[0]["kenteken"]), "AB-123-C")
	assertEqual(t, queryValue(t, spy.last(t), "kenteken"), "AB-123-C")
}

func TestRawMetadataDelegatesToTheSocrataClient(t *testing.T) {
	t.Parallel()

	client, spy := newClient(t, rdw.NewResponse(200, readFixture(t, "metadata_stub.json")))

	metadata, err := client.RawMetadata(context.Background(), rdw.DatasetRegisteredVehicles)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, fmt.Sprint(metadata["id"]), "m9d7-ebf2")

	if !strings.HasSuffix(spy.last(t).URL(), "/api/views/m9d7-ebf2.json") {
		t.Fatalf("url = %s", spy.last(t).URL())
	}
}

func TestStatsAndSessionResetsAreExposedOnTheClient(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t, jsonResponse("[]"))

	if _, err := client.RegisteredVehicles().Get(context.Background()); err != nil {
		t.Fatal(err)
	}

	assertEqual(t, client.Stats().Requests, uint64(1))

	client.ResetSession()
	assertEqual(t, client.Stats().SessionResets, uint64(1))

	client.ResetStats()
	assertEqual(t, client.Stats(), rdw.Stats{})
}
