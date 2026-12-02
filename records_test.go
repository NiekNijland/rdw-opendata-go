package rdw_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func fixtureRow(t *testing.T, name string) rdw.Row {
	t.Helper()

	decoder := json.NewDecoder(strings.NewReader(readFixture(t, name)))
	decoder.UseNumber()

	var row rdw.Row
	if err := decoder.Decode(&row); err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}

	return row
}

func TestHydratesARegisteredVehicleWithMixedTypes(t *testing.T) {
	t.Parallel()

	vehicle := rdw.RegisteredVehicleFromRow(fixtureRow(t, "vehicle_row.json"))

	equalPtr(t, vehicle.LicensePlate, "6ZNS30")
	equalPtr(t, vehicle.Brand, "VOLKSWAGEN")
	equalPtr(t, vehicle.CommercialName, "POLO")
	equalPtr(t, vehicle.SeatCount, 5)
	equalPtr(t, vehicle.EmptyMass, 1050)
	equalPtr(t, vehicle.CatalogPrice, "16890.50")
	equalPtr(t, vehicle.IsWamInsured, true)
	equalPtr(t, vehicle.CanBeTransferred, true)
	equalPtr(t, vehicle.HasOpenRecall, false)
	equalPtr(t, vehicle.RegistrationDate, time.Date(2022, 9, 30, 0, 0, 0, 0, time.UTC))
	assertEqual(t, vehicle.RegistrationDate.Format(time.RFC3339), "2022-09-30T00:00:00Z")
	equalPtr(t, vehicle.ApkExpiryDate, time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC))
	assertNil(t, vehicle.VehicleType)
	assertNil(t, vehicle.PrimaryColor)
}

func TestMissingAndEmptyValuesHydrateToNil(t *testing.T) {
	t.Parallel()

	vehicle := rdw.RegisteredVehicleFromRow(rdw.Row{"merk": "", "aantal_zitplaatsen": nil})

	assertNil(t, vehicle.Brand)
	assertNil(t, vehicle.SeatCount)
	assertEqual(t, vehicle, rdw.RegisteredVehicle{})
}

func TestEveryRecordHydratesFromAnEmptyRow(t *testing.T) {
	t.Parallel()

	_ = rdw.RegisteredVehicleFuelFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleAxleFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleBodyworkFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleBodyworkSpecificationFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleClassFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleSubcategoryFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleSpecialFeatureFromRow(rdw.Row{})
	_ = rdw.RegisteredVehicleTrackSetFromRow(rdw.Row{})
	_ = rdw.OdometerJudgementExplanationFromRow(rdw.Row{})
}

func TestHydrationCastsEachFieldWithItsCastType(t *testing.T) {
	t.Parallel()

	fuel := rdw.RegisteredVehicleFuelFromRow(rdw.Row{"kenteken": "AB123C", "nettomaximumvermogen": "88"})
	equalPtr(t, fuel.LicensePlate, "AB123C")
	equalPtr(t, fuel.NetMaximumPower, "88")

	axle := rdw.RegisteredVehicleAxleFromRow(rdw.Row{"as_nummer": json.Number("2"), "hefas": "Ja"})
	equalPtr(t, axle.AxleNumber, 2)
	equalPtr(t, axle.IsLiftAxle, true)
}
