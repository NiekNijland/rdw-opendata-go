package rdw

import "strings"

// Relations are typed relation loaders.
//
// Each method takes the source record and returns a pre-filtered QueryBuilder
// for the related dataset, so you can chain more filters before fetching.
// Methods fail with an error matching ErrMissingRelationKey when a join key is
// missing on the source, which prevents accidentally widening a query to
// "everything where kenteken is null".
type Relations struct {
	client *Client
}

func requireKey(value *string, property string) (string, error) {
	if value == nil || strings.TrimSpace(*value) == "" {
		return "", newMissingRelationKeyError(property)
	}

	return *value, nil
}

// FuelsFor returns the query for the related dataset. Fuels of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) FuelsFor(vehicle RegisteredVehicle) (*RegisteredVehicleFuelQuery, error) {
	plate, err := requireKey(vehicle.LicensePlate, "license_plate")
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleFuels().WhereEq(RegisteredVehicleFuelFieldLicensePlate, plate), nil
}

// AxlesFor returns the query for the related dataset. Axles of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) AxlesFor(vehicle RegisteredVehicle) (*RegisteredVehicleAxleQuery, error) {
	plate, err := requireKey(vehicle.LicensePlate, "license_plate")
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleAxles().WhereEq(RegisteredVehicleAxleFieldLicensePlate, plate), nil
}

// BodyworksFor returns the query for the related dataset. Bodyworks of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) BodyworksFor(vehicle RegisteredVehicle) (*RegisteredVehicleBodyworkQuery, error) {
	plate, err := requireKey(vehicle.LicensePlate, "license_plate")
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleBodyworks().WhereEq(RegisteredVehicleBodyworkFieldLicensePlate, plate), nil
}

// SubcategoriesFor returns the query for the related dataset. Subcategories of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) SubcategoriesFor(vehicle RegisteredVehicle) (*RegisteredVehicleSubcategoryQuery, error) {
	plate, err := requireKey(vehicle.LicensePlate, "license_plate")
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleSubcategories().WhereEq(RegisteredVehicleSubcategoryFieldLicensePlate, plate), nil
}

// SpecialFeaturesFor returns the query for the related dataset. Special features of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) SpecialFeaturesFor(vehicle RegisteredVehicle) (*RegisteredVehicleSpecialFeatureQuery, error) {
	plate, err := requireKey(vehicle.LicensePlate, "license_plate")
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleSpecialFeatures().WhereEq(RegisteredVehicleSpecialFeatureFieldLicensePlate, plate), nil
}

// TrackSetsFor returns the query for the related dataset. Track sets of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) TrackSetsFor(vehicle RegisteredVehicle) (*RegisteredVehicleTrackSetQuery, error) {
	plate, err := requireKey(vehicle.LicensePlate, "license_plate")
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleTrackSets().WhereEq(RegisteredVehicleTrackSetFieldLicensePlate, plate), nil
}

// OdometerJudgementFor returns the odometer judgement explanation of a vehicle.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) OdometerJudgementFor(
	vehicle RegisteredVehicle,
) (*OdometerJudgementExplanationQuery, error) {
	code, err := requireKey(vehicle.OdometerJudgementCode, "odometer_judgement_code")
	if err != nil {
		return nil, err
	}

	return r.client.OdometerJudgementExplanations().
		WhereEq(OdometerJudgementExplanationFieldOdometerJudgementCode, code), nil
}

// SpecificationsFor returns the specifications of a bodywork, joined on license plate and sequence number.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) SpecificationsFor(
	bodywork RegisteredVehicleBodywork,
) (*RegisteredVehicleBodyworkSpecificationQuery, error) {
	key, err := bodyworkKeys(bodywork)
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleBodyworkSpecifications().
		WhereEq(RegisteredVehicleBodyworkSpecificationFieldLicensePlate, key.plate).
		WhereEq(RegisteredVehicleBodyworkSpecificationFieldSequenceNumber, key.sequence), nil
}

// VehicleClassesFor returns the vehicle classes of a bodywork, joined on license plate and sequence number.
//
// It returns an error matching ErrMissingRelationKey when a join key is missing or blank on the source record.
func (r Relations) VehicleClassesFor(
	bodywork RegisteredVehicleBodywork,
) (*RegisteredVehicleClassQuery, error) {
	key, err := bodyworkKeys(bodywork)
	if err != nil {
		return nil, err
	}

	return r.client.RegisteredVehicleClasses().
		WhereEq(RegisteredVehicleClassFieldLicensePlate, key.plate).
		WhereEq(RegisteredVehicleClassFieldBodyworkSequenceNumber, key.sequence), nil
}

type bodyworkKey struct {
	plate    string
	sequence string
}

func bodyworkKeys(bodywork RegisteredVehicleBodywork) (bodyworkKey, error) {
	plate, err := requireKey(bodywork.LicensePlate, "license_plate")
	if err != nil {
		return bodyworkKey{}, err
	}

	sequence, err := requireKey(bodywork.SequenceNumber, "sequence_number")
	if err != nil {
		return bodyworkKey{}, err
	}

	return bodyworkKey{plate: plate, sequence: sequence}, nil
}
