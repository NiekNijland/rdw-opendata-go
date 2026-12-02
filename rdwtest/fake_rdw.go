package rdwtest

import (
	"net/http"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

// FakeRdw is a test double for rdw.Client, backed by a FakeTransport.
//
// It embeds *rdw.Client, so every typed method works unchanged. Seed rows per
// dataset, simulate failures and assert on recorded requests.
type FakeRdw struct {
	*rdw.Client

	transport *FakeTransport
}

// NewFakeRdw creates a fake with no seeded rows.
func NewFakeRdw() *FakeRdw {
	transport := NewFakeTransport()

	client, err := rdw.New(rdw.WithTransport(transport))
	if err != nil {
		panic("rdwtest: default configuration is invalid: " + err.Error()) //nolint:forbidigo // unreachable: the default configuration is valid
	}

	return &FakeRdw{Client: client, transport: transport}
}

// WithRows seeds raw Socrata rows (RDW field keys) for a dataset and returns the fake.
func (f *FakeRdw) WithRows(dataset rdw.DatasetID, rows ...rdw.Row) *FakeRdw {
	f.transport.SetRows(dataset.String(), rows)

	return f
}

// WithRegisteredVehicles seeds rows for the registered vehicles dataset.
func (f *FakeRdw) WithRegisteredVehicles(rows ...rdw.Row) *FakeRdw {
	return f.WithRows(rdw.DatasetRegisteredVehicles, rows...)
}

// WithRegisteredVehicleFuels seeds rows for the registered vehicle fuels dataset.
func (f *FakeRdw) WithRegisteredVehicleFuels(rows ...rdw.Row) *FakeRdw {
	return f.WithRows(rdw.DatasetRegisteredVehicleFuels, rows...)
}

// FailWith makes queries against a dataset fail with an HTTP 500 until cleared.
func (f *FakeRdw) FailWith(dataset rdw.DatasetID) {
	f.FailWithError(dataset, rdw.NewHTTPError(http.StatusInternalServerError, "Faked RDW failure."))
}

// FailWithError makes queries against a dataset fail with a specific error until cleared.
func (f *FakeRdw) FailWithError(dataset rdw.DatasetID, err error) {
	f.transport.FailWith(dataset.String(), err)
}

// ClearFailure stops failing queries against a dataset.
func (f *FakeRdw) ClearFailure(dataset rdw.DatasetID) {
	f.transport.ClearFailure(dataset.String())
}

// RecordedRequests returns every request served so far, for assertions.
func (f *FakeRdw) RecordedRequests() []RecordedRequest {
	return f.transport.RecordedRequests()
}
