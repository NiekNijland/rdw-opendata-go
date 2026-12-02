package rdwtest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

// RecordedRequest is a request the FakeTransport served.
type RecordedRequest struct {
	// Dataset is the Socrata dataset id the request targeted.
	Dataset string
	// Query holds the $select / $where / ... parameters that were sent.
	Query rdw.SoQLParams
}

// FakeTransport is an in-memory rdw.Transport: it serves pre-seeded rows per
// dataset and never touches the network.
//
// Query parameters are recorded for assertions but do not filter the returned
// rows. Seed exactly what the call should see. It is safe for concurrent use.
type FakeTransport struct {
	rows     map[string][]rdw.Row
	failures map[string]error
	requests []RecordedRequest
	mu       sync.Mutex
}

// NewFakeTransport creates an empty fake transport.
func NewFakeTransport() *FakeTransport {
	return &FakeTransport{
		rows:     make(map[string][]rdw.Row),
		failures: make(map[string]error),
	}
}

// SetRows replaces the rows served for a dataset.
func (t *FakeTransport) SetRows(datasetID string, rows []rdw.Row) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.rows[datasetID] = rows
}

// FailWith makes every request for a dataset fail with err until cleared.
func (t *FakeTransport) FailWith(datasetID string, err error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.failures[datasetID] = err
}

// ClearFailure stops failing requests for a dataset.
func (t *FakeTransport) ClearFailure(datasetID string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	delete(t.failures, datasetID)
}

// RecordedRequests returns every row request served so far, in order.
func (t *FakeTransport) RecordedRequests() []RecordedRequest {
	t.mu.Lock()
	defer t.mu.Unlock()

	requests := make([]RecordedRequest, len(t.requests))
	copy(requests, t.requests)

	return requests
}

// Do implements rdw.Transport.
func (t *FakeTransport) Do(_ context.Context, req *rdw.Request) (*rdw.Response, error) {
	dataset, ok := strings.CutPrefix(req.Path, "resource/")
	if ok {
		dataset, ok = strings.CutSuffix(dataset, ".json")
	}

	if !ok {
		return nil, rdw.NewInvalidResponseError("FakeTransport does not support metadata fetches.")
	}

	rows, err := t.serve(dataset, req)
	if err != nil {
		return nil, err
	}

	body, err := json.Marshal(rows)
	if err != nil {
		return nil, rdw.NewInvalidResponseError(fmt.Sprintf("Unable to serialize rows: %v", err))
	}

	return rdw.NewResponse(http.StatusOK, string(body)), nil
}

func (t *FakeTransport) serve(dataset string, req *rdw.Request) ([]rdw.Row, error) {
	t.mu.Lock()
	defer t.mu.Unlock()

	t.requests = append(t.requests, RecordedRequest{Dataset: dataset, Query: rdw.NewSoQLParams(req.Query...)})

	if err := t.failures[dataset]; err != nil {
		return nil, err
	}

	rows := t.rows[dataset]
	if rows == nil {
		return []rdw.Row{}, nil
	}

	return rows, nil
}
