package rdw_test

import (
	"context"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/rdwtest"
)

func FuzzDecodeResponseBody(f *testing.F) {
	for _, seed := range []string{`[]`, `{}`, `[{"a": 1}]`, `"x"`, `{"a":`, `[] []`, ``, `null`} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, body string) {
		spy := newSpy(rdw.NewResponse(200, body))

		client, err := rdw.NewSocrataClient(rdw.WithTransport(spy), rdw.WithClock(rdwtest.NewFakeClock()))
		if err != nil {
			t.Fatal(err)
		}

		rows, err := client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})
		if err != nil && rows != nil {
			t.Fatalf("rows and error: %v, %v", rows, err)
		}
	})
}

func FuzzRetryAfterAndRedirectHeaders(f *testing.F) {
	for _, seed := range []string{"5", "Tue, 14 Nov 2023 22:14:00 GMT", "", "-1", "soon", "/next?a=b&&c", "http://[::1"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, value string) {
		spy := newSpy(
			rdw.NewResponse(429, "").WithHeader("Retry-After", value),
			rdw.NewResponse(302, "").WithHeader("Location", value),
			rdw.NewResponse(200, "[]"),
		)

		client, err := rdw.NewSocrataClient(
			rdw.WithTransport(spy),
			rdw.WithClock(rdwtest.NewFakeClock()),
			rdw.WithMaxRetries(1),
		)
		if err != nil {
			t.Fatal(err)
		}

		_, _ = client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})
	})
}
