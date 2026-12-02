package rdw_test

import (
	"errors"
	"slices"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/data"
)

func descriptor(rdwKey, variant, property string) rdw.FieldDescriptor {
	return rdw.FieldDescriptor{RDWKey: rdwKey, Variant: variant, Property: property, Cast: data.CastString}
}

func TestSchemaRejectsADuplicateRDWKey(t *testing.T) {
	t.Parallel()

	schema := rdw.DatasetSchema{
		DatasetID: rdw.DatasetRegisteredVehicles,
		Record:    "RegisteredVehicle",
		Fields: []rdw.FieldDescriptor{
			descriptor("kenteken", "LicensePlate", "license_plate"),
			descriptor("kenteken", "AnotherCase", "another"),
		},
	}

	err := schema.Validate()

	assertKind(t, err, rdw.KindInvalidSchema)
	assertContains(t, err.Error(), `Duplicate rdwKey "kenteken"`)

	if !errors.Is(err, rdw.ErrInvalidSchema) {
		t.Fatal("error does not match ErrInvalidSchema")
	}
}

func TestSchemaRejectsADuplicateEnumCase(t *testing.T) {
	t.Parallel()

	schema := rdw.DatasetSchema{
		DatasetID: rdw.DatasetRegisteredVehicles,
		Record:    "RegisteredVehicle",
		Fields: []rdw.FieldDescriptor{
			descriptor("kenteken", "LicensePlate", "license_plate"),
			descriptor("merk", "LicensePlate", "brand"),
		},
	}

	assertContains(t, schema.Validate().Error(), `Duplicate enumCase "LicensePlate"`)
}

func TestSchemaRegistryRegistersAllTenInScopeDatasets(t *testing.T) {
	t.Parallel()

	registry := rdw.NewSchemaRegistry()

	for _, id := range rdw.DatasetIDs() {
		schema := registry.Get(id)

		assertEqual(t, schema.DatasetID, id)

		if len(schema.Fields) == 0 {
			t.Fatalf("%s has no fields", id)
		}

		if err := schema.Validate(); err != nil {
			t.Fatalf("%s: %v", id, err)
		}
	}

	assertEqual(t, len(registry.All()), 10)

	if registry.Get(rdw.DatasetID(0)) != nil {
		t.Fatal("unknown dataset has a schema")
	}
}

func TestExposedFieldsDropExcludedDescriptors(t *testing.T) {
	t.Parallel()

	schema := rdw.NewSchemaRegistry().Get(rdw.DatasetRegisteredVehicles)

	excluded := 0

	for _, field := range schema.Fields {
		if field.Cast == data.CastExcluded {
			excluded++
		}
	}

	exposed := schema.ExposedFields()

	if excluded == 0 {
		t.Fatal("RegisteredVehicle has known legacy/url fields to exclude")
	}

	assertEqual(t, len(exposed), len(schema.Fields)-excluded)

	for _, field := range exposed {
		assertEqual(t, field.IsExposed(), true)
	}
}

func TestCanonicalEnglishNamesMatchThePlan(t *testing.T) {
	t.Parallel()

	schema := rdw.NewSchemaRegistry().Get(rdw.DatasetRegisteredVehicles)

	variants := map[string]string{
		"handelsbenaming":                      "CommercialName",
		"datum_tenaamstelling_dt":              "RegistrationDate",
		"datum_eerste_toelating_dt":            "FirstAdmissionDate",
		"tenaamstellen_mogelijk":               "CanBeTransferred",
		"vervaldatum_apk_dt":                   "ApkExpiryDate",
		"openstaande_terugroepactie_indicator": "HasOpenRecall",
		"code_toelichting_tellerstandoordeel":  "OdometerJudgementCode",
	}

	for key, want := range variants {
		field, ok := schema.FindByRDWKey(key)
		if !ok || field.Variant != want {
			t.Fatalf("%s maps to %q, want %q", key, field.Variant, want)
		}
	}

	brand, ok := schema.FindByVariant("Brand")
	if !ok || brand.RDWKey != "merk" {
		t.Fatalf("Brand maps to %q", brand.RDWKey)
	}

	if _, ok := schema.FindByRDWKey("nope"); ok {
		t.Fatal("unknown key was found")
	}

	if _, ok := schema.FindByVariant("Nope"); ok {
		t.Fatal("unknown variant was found")
	}
}

func TestRegisteredVehiclesExposesVocabularyMetadata(t *testing.T) {
	t.Parallel()

	schema := rdw.NewSchemaRegistry().Get(rdw.DatasetRegisteredVehicles)
	withVocabulary := schema.FieldsWithVocabulary()

	variants := make([]string, 0, len(withVocabulary))
	for _, field := range withVocabulary {
		variants = append(variants, field.Variant)
	}

	want := []string{"VehicleType", "Brand", "CommercialName", "PrimaryColor", "SecondaryColor"}
	if !slices.Equal(variants, want) {
		t.Fatalf("variants = %v, want %v", variants, want)
	}

	vocabulary := func(variant string) rdw.ValueVocabulary {
		for _, field := range withVocabulary {
			if field.Variant == variant {
				return *field.Vocabulary
			}
		}

		t.Fatalf("no vocabulary for %s", variant)

		return rdw.ValueVocabulary{}
	}

	assertEqual(t, vocabulary("VehicleType").Exhaustive, true)
	assertEqual(t, slices.Contains(vocabulary("VehicleType").Values, "Personenauto"), true)
	assertEqual(t, vocabulary("Brand").Exhaustive, false)
	assertEqual(t, slices.Contains(vocabulary("Brand").Values, "VOLKSWAGEN"), true)
	assertEqual(t, vocabulary("PrimaryColor").Exhaustive, true)

	if !slices.Equal(vocabulary("PrimaryColor").Values, vocabulary("SecondaryColor").Values) {
		t.Fatal("color vocabulary must be identical on primary and secondary color fields")
	}
}

func TestVocabularyClosedMarksExhaustiveTrue(t *testing.T) {
	t.Parallel()

	vocabulary, err := rdw.NewValueVocabulary([]string{"a", "b", "c"}, true)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, vocabulary.Exhaustive, true)

	if !slices.Equal(vocabulary.Values, []string{"a", "b", "c"}) {
		t.Fatalf("values = %v", vocabulary.Values)
	}
}

func TestVocabularyExamplesMarksExhaustiveFalse(t *testing.T) {
	t.Parallel()

	vocabulary, err := rdw.NewValueVocabulary([]string{"a", "b"}, false)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, vocabulary.Exhaustive, false)
}

func TestVocabularyRejectsEmptyValues(t *testing.T) {
	t.Parallel()

	_, err := rdw.NewValueVocabulary(nil, true)

	assertKind(t, err, rdw.KindInvalidSchema)
}

func TestDatasetRegistryRegistersAllInScopeDatasets(t *testing.T) {
	t.Parallel()

	assertEqual(t, len(rdw.NewDatasetRegistry().All()), 10)
}

func TestDatasetRegistryLooksUpByID(t *testing.T) {
	t.Parallel()

	definition := rdw.NewDatasetRegistry().Get(rdw.DatasetRegisteredVehicles)

	assertEqual(t, definition.ID, rdw.DatasetRegisteredVehicles)
	assertEqual(t, definition.ID.String(), "m9d7-ebf2")
	assertEqual(t, definition.PublicName, "registeredVehicles")
}

func TestDatasetRegistryLooksUpByPublicName(t *testing.T) {
	t.Parallel()

	definition, err := rdw.NewDatasetRegistry().GetByName("odometerJudgementExplanations")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, definition.ID, rdw.DatasetOdometerJudgementExplanations)
}

func TestDatasetRegistryFailsForAnUnknownPublicName(t *testing.T) {
	t.Parallel()

	_, err := rdw.NewDatasetRegistry().GetByName("nonExistent")

	rdwErr := mustKind(t, err, rdw.KindDatasetNameNotFound)
	assertEqual(t, rdwErr.Message, `No dataset registered with public name "nonExistent".`)

	if !errors.Is(err, rdw.ErrDatasetNotFound) {
		t.Fatal("error does not match ErrDatasetNotFound")
	}
}

func TestDatasetIDsRoundTripThroughTheirSocrataID(t *testing.T) {
	t.Parallel()

	for _, id := range rdw.DatasetIDs() {
		parsed, err := rdw.ParseDatasetID(id.String())
		if err != nil {
			t.Fatal(err)
		}

		assertEqual(t, parsed, id)
		assertEqual(t, id.PublicName() != "", true)
	}

	_, err := rdw.ParseDatasetID("zzzz-zzzz")

	rdwErr := mustKind(t, err, rdw.KindDatasetIDNotFound)
	assertEqual(t, rdwErr.Message, `No dataset registered with id "zzzz-zzzz".`)
}

func TestUnknownDatasetIDsHaveNoName(t *testing.T) {
	t.Parallel()

	assertEqual(t, rdw.DatasetID(0).String(), "")
	assertEqual(t, rdw.DatasetID(0).PublicName(), "")
}
