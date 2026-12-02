package rdwtest_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/rdwtest"
)

func TestHydratesSeededRowsThroughTheRealQueryBuilder(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw().WithRegisteredVehicles(rdw.Row{
		"kenteken":        "AB123C",
		"merk":            "HONDA",
		"handelsbenaming": "CBR600RR",
		"cilinderinhoud":  "599",
	})

	record, found, err := fake.RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldBrand, "HONDA").
		First(context.Background())
	if err != nil || !found {
		t.Fatalf("First = %v, %v", found, err)
	}

	if record.LicensePlate == nil || *record.LicensePlate != "AB123C" {
		t.Fatalf("license plate = %v", record.LicensePlate)
	}

	if record.CommercialName == nil || *record.CommercialName != "CBR600RR" {
		t.Fatalf("commercial name = %v", record.CommercialName)
	}

	if record.EngineDisplacement == nil || *record.EngineDisplacement != 599 {
		t.Fatalf("engine displacement = %v", record.EngineDisplacement)
	}
}

func TestServesEachDatasetIndependently(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw().
		WithRegisteredVehicles(rdw.Row{"kenteken": "AB123C"}).
		WithRegisteredVehicleFuels(rdw.Row{"kenteken": "AB123C", "nettomaximumvermogen": "88"})

	fuel, _, err := fake.RegisteredVehicleFuels().First(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	vehicle, _, err := fake.RegisteredVehicles().First(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	if fuel.NetMaximumPower == nil || *fuel.NetMaximumPower != "88" {
		t.Fatalf("net maximum power = %v", fuel.NetMaximumPower)
	}

	if vehicle.LicensePlate == nil || *vehicle.LicensePlate != "AB123C" {
		t.Fatalf("license plate = %v", vehicle.LicensePlate)
	}
}

func TestReturnsEmptyWhenADatasetHasNoSeededRows(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw()

	_, found, err := fake.RegisteredVehicles().First(context.Background())
	if err != nil || found {
		t.Fatalf("First = %v, %v", found, err)
	}

	vehicles, err := fake.RegisteredVehicles().Get(context.Background())
	if err != nil || len(vehicles) != 0 {
		t.Fatalf("Get = %v, %v", vehicles, err)
	}
}

func TestRecordsRequestsForAssertions(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw().WithRegisteredVehicles()

	if _, err := fake.RegisteredVehicles().
		WhereEq(rdw.RegisteredVehicleFieldBrand, "HONDA").
		Get(context.Background()); err != nil {
		t.Fatal(err)
	}

	requests := fake.RecordedRequests()
	if len(requests) != 1 {
		t.Fatalf("requests = %d", len(requests))
	}

	if requests[0].Dataset != rdw.DatasetRegisteredVehicles.String() {
		t.Fatalf("dataset = %s", requests[0].Dataset)
	}

	if where, _ := requests[0].Query.Get("$where"); where != "merk = 'HONDA'" {
		t.Fatalf("where = %q", where)
	}
}

func TestSimulatesADatasetFailureUntilCleared(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw().WithRegisteredVehicles(rdw.Row{"kenteken": "AB123C"})
	fake.FailWith(rdw.DatasetRegisteredVehicles)

	_, err := fake.RegisteredVehicles().Get(context.Background())

	var rdwErr *rdw.Error
	if !errors.As(err, &rdwErr) || rdwErr.Kind != rdw.KindHTTP || rdwErr.Code != 500 {
		t.Fatalf("error = %v", err)
	}

	fake.ClearFailure(rdw.DatasetRegisteredVehicles)

	record, _, err := fake.RegisteredVehicles().First(context.Background())
	if err != nil || record.LicensePlate == nil || *record.LicensePlate != "AB123C" {
		t.Fatalf("First = %v, %v", record.LicensePlate, err)
	}
}

func TestSimulatesARateLimit(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw()
	fake.FailWithError(rdw.DatasetRegisteredVehicles, rdw.NewRateLimitError(5*time.Second, true, ""))

	_, err := fake.RegisteredVehicles().Get(context.Background())

	retryAfter, ok := rdw.RetryAfter(err)
	if !ok || retryAfter != 5*time.Second || !rdw.IsRateLimit(err) {
		t.Fatalf("RetryAfter = %v, %v (%v)", retryAfter, ok, err)
	}
}

func TestDoesNotSupportMetadataFetches(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw()

	_, err := fake.RawMetadata(context.Background(), rdw.DatasetRegisteredVehicles)
	if err == nil {
		t.Fatal("RawMetadata succeeded")
	}

	if !errors.Is(err, rdw.ErrInvalidResponse) {
		t.Fatalf("error = %v", err)
	}

	if want := "metadata"; !strings.Contains(err.Error(), want) {
		t.Fatalf("error %q does not mention %q", err, want)
	}
}

func TestSeedsRowsForAnyDataset(t *testing.T) {
	t.Parallel()

	fake := rdwtest.NewFakeRdw().WithRows(rdw.DatasetRegisteredVehicleAxles, rdw.Row{"as_nummer": 2})

	axles, err := fake.RegisteredVehicleAxles().Get(context.Background())
	if err != nil || len(axles) != 1 {
		t.Fatalf("Get = %v, %v", axles, err)
	}

	if axles[0].AxleNumber == nil || *axles[0].AxleNumber != 2 {
		t.Fatalf("axle number = %v", axles[0].AxleNumber)
	}
}

func TestFakeClockStartsAtTheDocumentedTimeAndAdvancesOnSleep(t *testing.T) {
	t.Parallel()

	clock := rdwtest.NewFakeClock()

	if clock.Now().Unix() != rdwtest.DefaultStart {
		t.Fatalf("now = %v", clock.Now())
	}

	if err := clock.Sleep(context.Background(), 1500*time.Millisecond); err != nil {
		t.Fatal(err)
	}

	if clock.Now().Sub(time.Unix(rdwtest.DefaultStart, 0)) != 1500*time.Millisecond {
		t.Fatalf("now = %v", clock.Now())
	}

	clock.SetNow(time.Unix(42, 0))

	if clock.Now().Unix() != 42 || rdwtest.NewFakeClockAt(time.Unix(7, 0)).Now().Unix() != 7 {
		t.Fatal("SetNow or NewFakeClockAt is wrong")
	}
}
