package rdw

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"github.com/NiekNijland/rdw-opendata-go/data"
)

// Row is a raw Socrata row: field key to decoded JSON value.
type Row = data.Row

// SocrataClient is a thin client that talks to opendata.rdw.nl.
//
// It sends the right headers, decodes JSON and applies the shared resilience
// options of Config (retries, backoff, delays, request window, redirects,
// cookies and Stats). HTTP 429 is retried first and surfaces as an
// ErrRateLimit error (with the Retry-After header extracted) only when the
// retries are exhausted. 404 and 410 are ErrNotFound and ErrGone, any other
// non-2xx response is ErrHTTP.
//
// A SocrataClient is safe for concurrent use.
type SocrataClient struct {
	engine *engine
	config Config
}

// NewSocrataClient creates a client after validating the options.
//
// It returns an error matching ErrInvalidConfig when an option is invalid.
func NewSocrataClient(options ...Option) (*SocrataClient, error) {
	current, err := newSettings(options)
	if err != nil {
		return nil, err
	}

	return &SocrataClient{engine: newEngine(current), config: current.Config}, nil
}

// Config returns the configuration in use.
func (c *SocrataClient) Config() Config {
	return c.config
}

// Stats returns the request statistics since creation or the last ResetStats.
func (c *SocrataClient) Stats() Stats {
	return c.engine.stats()
}

// ResetStats resets the statistics, which also restarts the request window.
func (c *SocrataClient) ResetStats() {
	c.engine.resetStats()
}

// ResetSession clears the session cookies.
func (c *SocrataClient) ResetSession() {
	c.engine.resetSession()
}

// GetRows fetches rows from a Socrata dataset.
//
// It returns an error when the request fails, RDW answers with a non-success
// status, or the payload is not a list of rows.
func (c *SocrataClient) GetRows(ctx context.Context, datasetID string, query SoQLParams) ([]Row, error) {
	payload, err := c.request(ctx, "resource/"+datasetID+".json", query)
	if err != nil {
		return nil, err
	}

	switch value := payload.(type) {
	case map[string]any:
		if len(value) == 0 {
			return []Row{}, nil
		}

		return nil, newInvalidResponseError("Expected a list of rows from Socrata, got an object.")
	case []any:
		rows := make([]Row, 0, len(value))

		for _, item := range value {
			row, ok := item.(map[string]any)
			if !ok {
				return nil, newInvalidResponseError("Expected every Socrata row to be an object.")
			}

			rows = append(rows, row)
		}

		return rows, nil
	default:
		return nil, newInvalidResponseError("Expected a JSON object or list from RDW, got a scalar.")
	}
}

// GetMetadata fetches a dataset's metadata document.
//
// It returns an error when the request fails, RDW answers with a non-success
// status, or the payload is not an object.
func (c *SocrataClient) GetMetadata(ctx context.Context, datasetID string) (Row, error) {
	payload, err := c.request(ctx, "api/views/"+datasetID+".json", SoQLParams{})
	if err != nil {
		return nil, err
	}

	metadata, ok := payload.(map[string]any)
	if !ok {
		return nil, newInvalidResponseError("Expected a metadata object from Socrata, got a list.")
	}

	return metadata, nil
}

func (c *SocrataClient) request(ctx context.Context, path string, query SoQLParams) (any, error) {
	request := &Request{
		BaseURL: c.config.BaseURL,
		Path:    path,
		Query:   query.pairs(),
		Headers: c.headers(),
	}

	body, err := c.engine.get(ctx, request)
	if err != nil {
		return nil, err
	}

	return decodeBody(body)
}

func decodeBody(body string) (any, error) {
	decoder := json.NewDecoder(bytes.NewReader([]byte(body)))
	decoder.UseNumber()

	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return nil, newInvalidResponseError(fmt.Sprintf("Failed to decode RDW JSON response: %v", err))
	}

	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, newInvalidResponseError("Failed to decode RDW JSON response: trailing characters")
	}

	switch decoded.(type) {
	case []any, map[string]any:
		return decoded, nil
	default:
		return nil, newInvalidResponseError("Expected a JSON object or list from RDW, got a scalar.")
	}
}

func (c *SocrataClient) headers() []Pair {
	headers := []Pair{
		{Name: "Accept", Value: "application/json"},
		{Name: "User-Agent", Value: c.config.UserAgent},
	}

	if c.config.AppToken != "" {
		headers = append(headers, Pair{Name: "X-App-Token", Value: c.config.AppToken})
	}

	return headers
}
