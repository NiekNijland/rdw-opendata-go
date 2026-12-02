package rdw_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func serve(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server
}

func TestDefaultTransportFetchesRowsOverHTTP(t *testing.T) {
	t.Parallel()

	var seen atomic.Value

	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		seen.Store(r.URL.String() + "|" + r.Header.Get("X-App-Token") + "|" + r.Header.Get("Accept"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"kenteken": "AB-123-C"}]`))
	})

	client, err := rdw.New(rdw.WithBaseURL(server.URL), rdw.WithAppToken("tok"))
	if err != nil {
		t.Fatal(err)
	}

	vehicles, err := client.RegisteredVehicles().WhereEq(fBrand, "A&B").Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(vehicles), 1)
	equalPtr(t, vehicles[0].LicensePlate, "AB-123-C")

	got, _ := seen.Load().(string)
	assertEqual(t, got, "/resource/m9d7-ebf2.json?%24where=merk%20%3D%20%27A%26B%27|tok|application/json")
}

func TestRedirectsAreFollowedByTheClientNotByNetHTTP(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32

	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)

		if strings.HasPrefix(r.URL.Path, "/resource/") {
			http.Redirect(w, r, "/final?x=1", http.StatusFound)

			return
		}

		_, _ = w.Write([]byte(`[{"a": 1}]`))
	})

	client, err := rdw.NewSocrataClient(rdw.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}

	rows, err := client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(rows), 1)
	assertEqual(t, hits.Load(), int32(2))
	assertEqual(t, client.Stats().Requests, uint64(2))
}

func TestDefaultTransportReplaysCookiesAndRetries(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	var cookie atomic.Value

	server := serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			http.SetCookie(w, &http.Cookie{
				Name: "session", Value: "abc", Secure: true, HttpOnly: true, SameSite: http.SameSiteStrictMode,
			})
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			cookie.Store(r.Header.Get("Cookie"))
			_, _ = w.Write([]byte(`[]`))
		}
	})

	client, err := rdw.NewSocrataClient(
		rdw.WithBaseURL(server.URL),
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{}); err != nil {
		t.Fatal(err)
	}

	got, _ := cookie.Load().(string)
	assertEqual(t, got, "session=abc")
	assertEqual(t, client.Stats().Retries, uint64(1))
}

func TestDefaultTransportReportsConnectionFailures(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL

	server.Close()

	client, err := rdw.NewSocrataClient(rdw.WithBaseURL(url))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})

	assertKind(t, err, rdw.KindTransport)
}

func TestDefaultTransportTimesOutSlowServers(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})

	server := serve(t, func(http.ResponseWriter, *http.Request) {
		<-release
	})
	t.Cleanup(func() { close(release) })

	client, err := rdw.NewSocrataClient(rdw.WithBaseURL(server.URL), rdw.WithRequestTimeout(50*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})

	assertKind(t, err, rdw.KindTransport)
}

func TestDefaultTransportHonoursContextCancellation(t *testing.T) {
	t.Parallel()

	release := make(chan struct{})

	server := serve(t, func(http.ResponseWriter, *http.Request) {
		<-release
	})
	t.Cleanup(func() { close(release) })

	client, err := rdw.NewSocrataClient(rdw.WithBaseURL(server.URL), rdw.WithMaxRetries(3))
	if err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	_, err = client.GetRows(ctx, "abcd-1234", rdw.SoQLParams{})

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
}

func TestDefaultTransportRejectsAnInvalidBaseURL(t *testing.T) {
	t.Parallel()

	client, err := rdw.NewSocrataClient(rdw.WithBaseURL("http://bad host"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})

	assertKind(t, err, rdw.KindTransport)
}

func TestDefaultTransportSendsRequestsThroughTheConfiguredProxy(t *testing.T) {
	t.Parallel()

	var target atomic.Value

	proxy := serve(t, func(w http.ResponseWriter, r *http.Request) {
		target.Store(r.Method + " " + r.URL.String())
		_, _ = w.Write([]byte(`[]`))
	})

	client, err := rdw.NewSocrataClient(
		rdw.WithBaseURL("http://rdw.invalid"),
		rdw.WithProxyURL(proxy.URL),
	)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{}); err != nil {
		t.Fatal(err)
	}

	got, _ := target.Load().(string)
	if !strings.HasPrefix(got, "GET http://rdw.invalid/resource/abcd-1234.json") {
		t.Fatalf("proxy saw %q", got)
	}
}

func TestDefaultTransportReportsBodyReadFailures(t *testing.T) {
	t.Parallel()

	server := serve(t, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", "100")
		_, _ = w.Write([]byte("[]"))
	})

	client, err := rdw.NewSocrataClient(rdw.WithBaseURL(server.URL))
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})

	assertKind(t, err, rdw.KindTransport)
}
