package rdw_test

import (
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/data"
)

func assertFieldsMatchSchema[F rdw.Field](t *testing.T, schema *rdw.DatasetSchema, fields []F) {
	t.Helper()

	assertEqual(t, len(fields), len(schema.ExposedFields()))

	for _, field := range fields {
		descriptor, ok := schema.FindByVariant(field.Name())
		if !ok {
			t.Fatalf("%s has no descriptor for %s", schema.Record, field.Name())
		}

		assertEqual(t, field.RDWKey(), descriptor.RDWKey)
		assertEqual(t, field.CastType(), descriptor.Cast)
		assertEqual(t, descriptor.IsExposed(), true)
	}
}

func TestFieldsMatchTheirSchema(t *testing.T) {
	t.Parallel()

	t.Run("registered vehicle", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(t, rdw.RegisteredVehicle{}.Schema(), rdw.AllRegisteredVehicleFields())
	})
	t.Run("fuel", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(t, rdw.RegisteredVehicleFuel{}.Schema(), rdw.AllRegisteredVehicleFuelFields())
	})
	t.Run("axle", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(t, rdw.RegisteredVehicleAxle{}.Schema(), rdw.AllRegisteredVehicleAxleFields())
	})
	t.Run("bodywork", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(t, rdw.RegisteredVehicleBodywork{}.Schema(), rdw.AllRegisteredVehicleBodyworkFields())
	})
	t.Run("bodywork specification", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(
			t,
			rdw.RegisteredVehicleBodyworkSpecification{}.Schema(),
			rdw.AllRegisteredVehicleBodyworkSpecificationFields(),
		)
	})
	t.Run("class", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(t, rdw.RegisteredVehicleClass{}.Schema(), rdw.AllRegisteredVehicleClassFields())
	})
	t.Run("subcategory", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(
			t, rdw.RegisteredVehicleSubcategory{}.Schema(), rdw.AllRegisteredVehicleSubcategoryFields(),
		)
	})
	t.Run("special feature", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(
			t, rdw.RegisteredVehicleSpecialFeature{}.Schema(), rdw.AllRegisteredVehicleSpecialFeatureFields(),
		)
	})
	t.Run("track set", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(t, rdw.RegisteredVehicleTrackSet{}.Schema(), rdw.AllRegisteredVehicleTrackSetFields())
	})
	t.Run("odometer judgement explanation", func(t *testing.T) {
		t.Parallel()
		assertFieldsMatchSchema(
			t, rdw.OdometerJudgementExplanation{}.Schema(), rdw.AllOdometerJudgementExplanationFields(),
		)
	})
}

func TestOutOfRangeFieldsReportNothing(t *testing.T) {
	t.Parallel()

	field := rdw.RegisteredVehicleField(250)

	assertEqual(t, field.RDWKey(), "")
	assertEqual(t, field.Name(), "")
	assertEqual(t, field.CastType(), data.CastType(0))
}
