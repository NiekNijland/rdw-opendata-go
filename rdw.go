package rdw

import "context"

// Client is the public entry point.
//
// Create it with New and optional configuration options (app token, timeout,
// user agent, resilience options) and call one of the dataset methods to
// obtain a typed QueryBuilder. Raw row and metadata fetches are exposed for
// advanced use cases the typed API does not cover.
//
// A Client is safe for concurrent use.
type Client struct {
	socrata *SocrataClient
}

// New creates a client after validating the options.
//
// It returns an error matching ErrInvalidConfig when an option is invalid.
func New(options ...Option) (*Client, error) {
	socrata, err := NewSocrataClient(options...)
	if err != nil {
		return nil, err
	}

	return FromSocrataClient(socrata), nil
}

// FromSocrataClient creates a client around a pre-built SocrataClient.
func FromSocrataClient(socrata *SocrataClient) *Client {
	return &Client{socrata: socrata}
}

// Config returns the configuration in use.
func (c *Client) Config() Config {
	return c.socrata.Config()
}

// Datasets returns the dataset registry.
func (*Client) Datasets() DatasetRegistry {
	return NewDatasetRegistry()
}

// Schemas returns the schema registry.
func (*Client) Schemas() SchemaRegistry {
	return NewSchemaRegistry()
}

// Socrata returns the underlying Socrata client.
func (c *Client) Socrata() *SocrataClient {
	return c.socrata
}

// Stats returns the request statistics of the underlying client.
func (c *Client) Stats() Stats {
	return c.socrata.Stats()
}

// ResetStats resets the statistics, which also restarts the request window.
func (c *Client) ResetStats() {
	c.socrata.ResetStats()
}

// ResetSession clears the session cookies of the underlying client.
func (c *Client) ResetSession() {
	c.socrata.ResetSession()
}

// RegisteredVehicles returns a query builder for dataset m9d7-ebf2.
func (c *Client) RegisteredVehicles() *RegisteredVehicleQuery {
	return newQueryBuilder[RegisteredVehicle, RegisteredVehicleField](
		c.socrata, DatasetRegisteredVehicles, RegisteredVehicleFromRow)
}

// RegisteredVehicleFuels returns a query builder for dataset 8ys7-d773.
func (c *Client) RegisteredVehicleFuels() *RegisteredVehicleFuelQuery {
	return newQueryBuilder[RegisteredVehicleFuel, RegisteredVehicleFuelField](
		c.socrata, DatasetRegisteredVehicleFuels, RegisteredVehicleFuelFromRow)
}

// RegisteredVehicleAxles returns a query builder for dataset 3huj-srit.
func (c *Client) RegisteredVehicleAxles() *RegisteredVehicleAxleQuery {
	return newQueryBuilder[RegisteredVehicleAxle, RegisteredVehicleAxleField](
		c.socrata, DatasetRegisteredVehicleAxles, RegisteredVehicleAxleFromRow)
}

// RegisteredVehicleBodyworks returns a query builder for dataset vezc-m2t6.
func (c *Client) RegisteredVehicleBodyworks() *RegisteredVehicleBodyworkQuery {
	return newQueryBuilder[RegisteredVehicleBodywork, RegisteredVehicleBodyworkField](
		c.socrata, DatasetRegisteredVehicleBodyworks, RegisteredVehicleBodyworkFromRow)
}

// RegisteredVehicleBodyworkSpecifications returns a query builder for dataset jhie-znh9.
func (c *Client) RegisteredVehicleBodyworkSpecifications() *RegisteredVehicleBodyworkSpecificationQuery {
	return newQueryBuilder[RegisteredVehicleBodyworkSpecification, RegisteredVehicleBodyworkSpecificationField](
		c.socrata, DatasetRegisteredVehicleBodyworkSpecifications, RegisteredVehicleBodyworkSpecificationFromRow)
}

// RegisteredVehicleClasses returns a query builder for dataset kmfi-hrps.
func (c *Client) RegisteredVehicleClasses() *RegisteredVehicleClassQuery {
	return newQueryBuilder[RegisteredVehicleClass, RegisteredVehicleClassField](
		c.socrata, DatasetRegisteredVehicleClasses, RegisteredVehicleClassFromRow)
}

// RegisteredVehicleSubcategories returns a query builder for dataset 2ba7-embk.
func (c *Client) RegisteredVehicleSubcategories() *RegisteredVehicleSubcategoryQuery {
	return newQueryBuilder[RegisteredVehicleSubcategory, RegisteredVehicleSubcategoryField](
		c.socrata, DatasetRegisteredVehicleSubcategories, RegisteredVehicleSubcategoryFromRow)
}

// RegisteredVehicleSpecialFeatures returns a query builder for dataset 7ug8-2dtt.
func (c *Client) RegisteredVehicleSpecialFeatures() *RegisteredVehicleSpecialFeatureQuery {
	return newQueryBuilder[RegisteredVehicleSpecialFeature, RegisteredVehicleSpecialFeatureField](
		c.socrata, DatasetRegisteredVehicleSpecialFeatures, RegisteredVehicleSpecialFeatureFromRow)
}

// RegisteredVehicleTrackSets returns a query builder for dataset 3xwf-ince.
func (c *Client) RegisteredVehicleTrackSets() *RegisteredVehicleTrackSetQuery {
	return newQueryBuilder[RegisteredVehicleTrackSet, RegisteredVehicleTrackSetField](
		c.socrata, DatasetRegisteredVehicleTrackSets, RegisteredVehicleTrackSetFromRow)
}

// OdometerJudgementExplanations returns a query builder for dataset jqs4-4kvw.
func (c *Client) OdometerJudgementExplanations() *OdometerJudgementExplanationQuery {
	return newQueryBuilder[OdometerJudgementExplanation, OdometerJudgementExplanationField](
		c.socrata, DatasetOdometerJudgementExplanations, OdometerJudgementExplanationFromRow)
}

// Relations returns the typed loaders that navigate between datasets.
func (c *Client) Relations() Relations {
	return Relations{client: c}
}

// RawRows fetches rows for a known dataset, as the Socrata API delivers them.
func (c *Client) RawRows(ctx context.Context, dataset DatasetID, query SoQLParams) ([]Row, error) {
	return c.socrata.GetRows(ctx, dataset.String(), query)
}

// RawMetadata fetches the raw metadata document for a known dataset.
func (c *Client) RawMetadata(ctx context.Context, dataset DatasetID) (Row, error) {
	return c.socrata.GetMetadata(ctx, dataset.String())
}
