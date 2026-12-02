package rdw_test

import (
	"context"
	"embed"
	"errors"
	"strings"
	"sync"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

var errNoQueuedResponse = errors.New("no more queued responses")

type result struct {
	response *rdw.Response
	err      error
}

// spyTransport replays queued results and records every request it receives.
type spyTransport struct {
	results  []result
	requests []rdw.Request
	mu       sync.Mutex
}

func newSpy(responses ...*rdw.Response) *spyTransport {
	spy := &spyTransport{}
	for _, response := range responses {
		spy.results = append(spy.results, result{response: response})
	}

	return spy
}

func newSpyResults(results ...result) *spyTransport {
	return &spyTransport{results: results}
}

func (s *spyTransport) Do(_ context.Context, req *rdw.Request) (*rdw.Response, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.requests = append(s.requests, *req)

	if len(s.results) == 0 {
		return nil, rdw.NewTransportError(errNoQueuedResponse)
	}

	next := s.results[0]
	s.results = s.results[1:]

	return next.response, next.err
}

func (s *spyTransport) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return len(s.requests)
}

func (s *spyTransport) at(t *testing.T, index int) rdw.Request {
	t.Helper()

	s.mu.Lock()
	defer s.mu.Unlock()

	if index >= len(s.requests) {
		t.Fatalf("spy transport: no request at index %d", index)
	}

	return s.requests[index]
}

func (s *spyTransport) last(t *testing.T) rdw.Request {
	t.Helper()

	return s.at(t, s.count()-1)
}

func jsonResponse(body string) *rdw.Response {
	return rdw.NewResponse(200, body)
}

func newSocrata(t *testing.T, spy *spyTransport, options ...rdw.Option) *rdw.SocrataClient {
	t.Helper()

	client, err := rdw.NewSocrataClient(append([]rdw.Option{rdw.WithTransport(spy)}, options...)...)
	if err != nil {
		t.Fatalf("NewSocrataClient: %v", err)
	}

	return client
}

func newClient(t *testing.T, responses ...*rdw.Response) (*rdw.Client, *spyTransport) {
	t.Helper()

	spy := newSpy(responses...)

	client, err := rdw.New(rdw.WithTransport(spy))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	return client, spy
}

type vehicleBuilder = *rdw.RegisteredVehicleQuery

func newBuilder(t *testing.T, responses ...*rdw.Response) (vehicleBuilder, *spyTransport) {
	t.Helper()

	client, spy := newClient(t, responses...)

	return client.RegisteredVehicles(), spy
}

func paramsOf[R any, F rdw.Field](t *testing.T, builder *rdw.QueryBuilder[R, F]) rdw.SoQLParams {
	t.Helper()

	params, err := builder.ToSoQLParams()
	if err != nil {
		t.Fatalf("ToSoQLParams: %v", err)
	}

	return params
}

//go:embed testdata/*.json
var fixtures embed.FS

func readFixture(t *testing.T, name string) string {
	t.Helper()

	content, err := fixtures.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatalf("fixture %s: %v", name, err)
	}

	return string(content)
}

func ptr[T any](value T) *T {
	return &value
}

func equalPtr[T comparable](t *testing.T, got *T, want T) {
	t.Helper()

	if got == nil {
		t.Fatalf("got nil, want %v", want)
	}

	if *got != want {
		t.Fatalf("got %v, want %v", *got, want)
	}
}

func assertNil[T any](t *testing.T, got *T) {
	t.Helper()

	if got != nil {
		t.Fatalf("got %v, want nil", *got)
	}
}

func assertEqual[T comparable](t *testing.T, got, want T) {
	t.Helper()

	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func assertContains(t *testing.T, text, part string) {
	t.Helper()

	if !strings.Contains(text, part) {
		t.Fatalf("%q does not contain %q", text, part)
	}
}

func assertParam(t *testing.T, params rdw.SoQLParams, key, want string) {
	t.Helper()

	got, ok := params.Get(key)
	if !ok {
		t.Fatalf("param %s is not set", key)
	}

	assertEqual(t, got, want)
}

func queryValue(t *testing.T, request rdw.Request, name string) string {
	t.Helper()

	value, ok := request.QueryValue(name)
	if !ok {
		t.Fatalf("query parameter %s is not set", name)
	}

	return value
}

func assertKind(t *testing.T, err error, kind rdw.Kind) {
	t.Helper()

	_ = mustKind(t, err, kind)
}

func mustKind(t *testing.T, err error, kind rdw.Kind) *rdw.Error {
	t.Helper()

	var rdwErr *rdw.Error
	if !errors.As(err, &rdwErr) {
		t.Fatalf("error %v is not an *rdw.Error", err)
	}

	if rdwErr.Kind != kind {
		t.Fatalf("kind = %d (%v), want %d", rdwErr.Kind, err, kind)
	}

	return rdwErr
}
