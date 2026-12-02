// Package rdw is a typed client for the RDW Open Data Voertuigen datasets.
//
// It avoids magic Dutch field strings: every dataset has a generated field
// type with English names, every row hydrates into a typed record, and dates
// are time.Time values at midnight UTC.
//
// Create a Client with New and call one method per dataset to obtain a typed,
// immutable QueryBuilder:
//
//	client, err := rdw.New(rdw.WithAppToken("YOUR_SOCRATA_APP_TOKEN"))
//	if err != nil {
//		return err
//	}
//
//	vehicles, err := client.RegisteredVehicles().
//		WhereEq(rdw.RegisteredVehicleFieldCommercialName, "POLO").
//		WhereEq(rdw.RegisteredVehicleFieldCanBeTransferred, true).
//		OrderBy(rdw.RegisteredVehicleFieldRegistrationDate, rdw.Desc).
//		Limit(10).
//		Get(ctx)
//
// All HTTP goes through a small Transport interface with retries, backoff,
// request delays, a request window, redirects, session cookies and Stats
// applied by the client. Test doubles live in the rdwtest package.
//
// This is the Go port of the Rust crate rdw-opendata and the PHP package
// nieknijland/rdw-opendata-php.
package rdw
