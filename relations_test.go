package rdw_test

import (
	"context"
	"errors"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func vehicleWithPlate(plate string) rdw.RegisteredVehicle {
	return rdw.RegisteredVehicle{LicensePlate: ptr(plate)}
}

func assertPlateFilter(t *testing.T, spy *spyTransport, dataset string) {
	t.Helper()

	request := spy.last(t)
	assertEqual(t, queryValue(t, request, "$where"), "kenteken = '6ZNS30'")
	assertContains(t, request.URL(), "/resource/"+dataset+".json")
}

func TestPlateRelationsFilterByLicensePlate(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		run     func(rdw.Relations, rdw.RegisteredVehicle) error
		dataset string
	}{
		"fuels": {
			func(r rdw.Relations, v rdw.RegisteredVehicle) error {
				builder, err := r.FuelsFor(v)
				if err != nil {
					return err
				}

				_, err = builder.Get(context.Background())

				return err
			}, "8ys7-d773",
		},
		"axles": {
			func(r rdw.Relations, v rdw.RegisteredVehicle) error {
				builder, err := r.AxlesFor(v)
				if err != nil {
					return err
				}

				_, err = builder.Get(context.Background())

				return err
			}, "3huj-srit",
		},
		"bodyworks": {
			func(r rdw.Relations, v rdw.RegisteredVehicle) error {
				builder, err := r.BodyworksFor(v)
				if err != nil {
					return err
				}

				_, err = builder.Get(context.Background())

				return err
			}, "vezc-m2t6",
		},
		"subcategories": {
			func(r rdw.Relations, v rdw.RegisteredVehicle) error {
				builder, err := r.SubcategoriesFor(v)
				if err != nil {
					return err
				}

				_, err = builder.Get(context.Background())

				return err
			}, "2ba7-embk",
		},
		"special features": {
			func(r rdw.Relations, v rdw.RegisteredVehicle) error {
				builder, err := r.SpecialFeaturesFor(v)
				if err != nil {
					return err
				}

				_, err = builder.Get(context.Background())

				return err
			}, "7ug8-2dtt",
		},
		"track sets": {
			func(r rdw.Relations, v rdw.RegisteredVehicle) error {
				builder, err := r.TrackSetsFor(v)
				if err != nil {
					return err
				}

				_, err = builder.Get(context.Background())

				return err
			}, "3xwf-ince",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			client, spy := newClient(t, rdw.NewResponse(200, "[]"))

			if err := test.run(client.Relations(), vehicleWithPlate("6ZNS30")); err != nil {
				t.Fatal(err)
			}

			assertPlateFilter(t, spy, test.dataset)
		})
	}
}

func TestOdometerJudgementRelationFiltersByCode(t *testing.T) {
	t.Parallel()

	client, spy := newClient(t, rdw.NewResponse(200, "[]"))
	source := rdw.RegisteredVehicle{OdometerJudgementCode: ptr("01")}

	builder, err := client.Relations().OdometerJudgementFor(source)
	if err != nil {
		t.Fatal(err)
	}

	if _, _, err := builder.First(context.Background()); err != nil {
		t.Fatal(err)
	}

	request := spy.last(t)
	assertEqual(t, queryValue(t, request, "$where"), "code_toelichting_tellerstandoordeel = '01'")
	assertContains(t, request.URL(), "/resource/jqs4-4kvw.json")
}

func TestOdometerJudgementRelationFailsWithoutACode(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)

	_, err := client.Relations().OdometerJudgementFor(rdw.RegisteredVehicle{})

	assertContains(t, err.Error(), `"odometer_judgement_code"`)
}

func TestBodyworkSpecificationsRelationUsesACompositeKey(t *testing.T) {
	t.Parallel()

	client, spy := newClient(t, rdw.NewResponse(200, "[]"))
	bodywork := rdw.RegisteredVehicleBodywork{LicensePlate: ptr("6ZNS30"), SequenceNumber: ptr("1")}

	builder, err := client.Relations().SpecificationsFor(bodywork)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := builder.Get(context.Background()); err != nil {
		t.Fatal(err)
	}

	assertEqual(
		t,
		queryValue(t, spy.last(t), "$where"),
		"(kenteken = '6ZNS30') AND (carrosserie_volgnummer = '1')",
	)
}

func TestVehicleClassesRelationUsesACompositeKey(t *testing.T) {
	t.Parallel()

	client, spy := newClient(t, rdw.NewResponse(200, "[]"))
	bodywork := rdw.RegisteredVehicleBodywork{LicensePlate: ptr("6ZNS30"), SequenceNumber: ptr("2")}

	builder, err := client.Relations().VehicleClassesFor(bodywork)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := builder.Get(context.Background()); err != nil {
		t.Fatal(err)
	}

	request := spy.last(t)
	assertContains(t, request.URL(), "/resource/kmfi-hrps.json")
	assertEqual(
		t,
		queryValue(t, request, "$where"),
		"(kenteken = '6ZNS30') AND (carrosserie_volgnummer = '2')",
	)
}

func TestRelationFailsWhenTheJoinKeyIsMissing(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)

	_, err := client.Relations().FuelsFor(rdw.RegisteredVehicle{})

	rdwErr := mustKind(t, err, rdw.KindMissingRelationKey)
	assertEqual(t, rdwErr.Message, `Cannot resolve relation: source record property "license_plate" is missing.`)

	if !errors.Is(err, rdw.ErrMissingRelationKey) {
		t.Fatal("error does not match ErrMissingRelationKey")
	}
}

func TestRelationFailsWhenACompositeJoinIsPartiallyMissing(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)
	bodywork := rdw.RegisteredVehicleBodywork{LicensePlate: ptr("6ZNS30")}

	_, err := client.Relations().SpecificationsFor(bodywork)
	assertContains(t, err.Error(), `"sequence_number"`)

	_, err = client.Relations().VehicleClassesFor(rdw.RegisteredVehicleBodywork{})
	assertContains(t, err.Error(), `"license_plate"`)
}

func TestRelationFailsWhenTheJoinKeyIsWhitespaceOnly(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)

	_, err := client.Relations().FuelsFor(vehicleWithPlate("   "))

	assertKind(t, err, rdw.KindMissingRelationKey)
	assertContains(t, err.Error(), "Cannot resolve relation")
}
