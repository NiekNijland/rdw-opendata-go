package rdw

import "fmt"

// DatasetID identifies one of the supported RDW Voertuigen datasets.
type DatasetID uint8

// The supported datasets.
const (
	// DatasetRegisteredVehicles is m9d7-ebf2, the registered vehicles.
	DatasetRegisteredVehicles DatasetID = iota + 1
	// DatasetRegisteredVehicleFuels is 8ys7-d773, fuels and emissions per vehicle.
	DatasetRegisteredVehicleFuels
	// DatasetRegisteredVehicleAxles is 3huj-srit, axles per vehicle.
	DatasetRegisteredVehicleAxles
	// DatasetRegisteredVehicleBodyworks is vezc-m2t6, bodyworks per vehicle.
	DatasetRegisteredVehicleBodyworks
	// DatasetRegisteredVehicleBodyworkSpecifications is jhie-znh9, bodywork specifications.
	DatasetRegisteredVehicleBodyworkSpecifications
	// DatasetRegisteredVehicleClasses is kmfi-hrps, vehicle classes.
	DatasetRegisteredVehicleClasses
	// DatasetRegisteredVehicleSubcategories is 2ba7-embk, vehicle subcategories.
	DatasetRegisteredVehicleSubcategories
	// DatasetRegisteredVehicleSpecialFeatures is 7ug8-2dtt, special features.
	DatasetRegisteredVehicleSpecialFeatures
	// DatasetRegisteredVehicleTrackSets is 3xwf-ince, track sets.
	DatasetRegisteredVehicleTrackSets
	// DatasetOdometerJudgementExplanations is jqs4-4kvw, odometer judgement explanations.
	DatasetOdometerJudgementExplanations
)

// DatasetIDs returns every supported dataset.
func DatasetIDs() []DatasetID {
	return []DatasetID{
		DatasetRegisteredVehicles,
		DatasetRegisteredVehicleFuels,
		DatasetRegisteredVehicleAxles,
		DatasetRegisteredVehicleBodyworks,
		DatasetRegisteredVehicleBodyworkSpecifications,
		DatasetRegisteredVehicleClasses,
		DatasetRegisteredVehicleSubcategories,
		DatasetRegisteredVehicleSpecialFeatures,
		DatasetRegisteredVehicleTrackSets,
		DatasetOdometerJudgementExplanations,
	}
}

// String returns the Socrata dataset id, for example m9d7-ebf2.
func (d DatasetID) String() string {
	switch d {
	case DatasetRegisteredVehicles:
		return "m9d7-ebf2"
	case DatasetRegisteredVehicleFuels:
		return "8ys7-d773"
	case DatasetRegisteredVehicleAxles:
		return "3huj-srit"
	case DatasetRegisteredVehicleBodyworks:
		return "vezc-m2t6"
	case DatasetRegisteredVehicleBodyworkSpecifications:
		return "jhie-znh9"
	case DatasetRegisteredVehicleClasses:
		return "kmfi-hrps"
	case DatasetRegisteredVehicleSubcategories:
		return "2ba7-embk"
	case DatasetRegisteredVehicleSpecialFeatures:
		return "7ug8-2dtt"
	case DatasetRegisteredVehicleTrackSets:
		return "3xwf-ince"
	case DatasetOdometerJudgementExplanations:
		return "jqs4-4kvw"
	default:
		return ""
	}
}

// PublicName returns the camelCase public name, for example registeredVehicles.
func (d DatasetID) PublicName() string {
	switch d {
	case DatasetRegisteredVehicles:
		return "registeredVehicles"
	case DatasetRegisteredVehicleFuels:
		return "registeredVehicleFuels"
	case DatasetRegisteredVehicleAxles:
		return "registeredVehicleAxles"
	case DatasetRegisteredVehicleBodyworks:
		return "registeredVehicleBodyworks"
	case DatasetRegisteredVehicleBodyworkSpecifications:
		return "registeredVehicleBodyworkSpecifications"
	case DatasetRegisteredVehicleClasses:
		return "registeredVehicleClasses"
	case DatasetRegisteredVehicleSubcategories:
		return "registeredVehicleSubcategories"
	case DatasetRegisteredVehicleSpecialFeatures:
		return "registeredVehicleSpecialFeatures"
	case DatasetRegisteredVehicleTrackSets:
		return "registeredVehicleTrackSets"
	case DatasetOdometerJudgementExplanations:
		return "odometerJudgementExplanations"
	default:
		return ""
	}
}

// ParseDatasetID looks a dataset up by its Socrata id.
//
// It returns an error matching ErrDatasetNotFound when no dataset has this id.
func ParseDatasetID(id string) (DatasetID, error) {
	for _, dataset := range DatasetIDs() {
		if dataset.String() == id {
			return dataset, nil
		}
	}

	return 0, &Error{
		Kind:    KindDatasetIDNotFound,
		Message: fmt.Sprintf("No dataset registered with id %q.", id),
	}
}

// DatasetDefinition is a registered dataset: its id and public name.
type DatasetDefinition struct {
	// PublicName is the camelCase public name.
	PublicName string
	// ID is the Socrata dataset id.
	ID DatasetID
}

// DatasetRegistry looks every in-scope dataset up by id or public name.
type DatasetRegistry struct{}

// NewDatasetRegistry creates the registry.
func NewDatasetRegistry() DatasetRegistry {
	return DatasetRegistry{}
}

// All returns every registered dataset.
func (DatasetRegistry) All() []DatasetDefinition {
	ids := DatasetIDs()
	definitions := make([]DatasetDefinition, 0, len(ids))

	for _, id := range ids {
		definitions = append(definitions, DatasetDefinition{ID: id, PublicName: id.PublicName()})
	}

	return definitions
}

// Get looks a dataset up by id.
func (DatasetRegistry) Get(id DatasetID) DatasetDefinition {
	return DatasetDefinition{ID: id, PublicName: id.PublicName()}
}

// GetByName looks a dataset up by public name.
//
// It returns an error matching ErrDatasetNotFound when no dataset has this public name.
func (r DatasetRegistry) GetByName(publicName string) (DatasetDefinition, error) {
	for _, id := range DatasetIDs() {
		if id.PublicName() == publicName {
			return r.Get(id), nil
		}
	}

	return DatasetDefinition{}, &Error{
		Kind:    KindDatasetNameNotFound,
		Message: fmt.Sprintf("No dataset registered with public name %q.", publicName),
	}
}
