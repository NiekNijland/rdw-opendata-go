package rdw_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func TestGetRowsDecodesAJSONArray(t *testing.T) {
	t.Parallel()

	spy := newSpy(jsonResponse(`[{"kenteken": "AB-123-C"}, {"kenteken": "XY-987-Z"}]`))
	client := newSocrata(t, spy)

	rows, err := client.GetRows(
		context.Background(),
		"m9d7-ebf2",
		rdw.NewSoQLParams(rdw.Pair{Name: "handelsbenaming", Value: "GSX-R 1100"}),
	)
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(rows), 2)
	assertEqual(t, fmt.Sprint(rows[0]["kenteken"]), "AB-123-C")
	assertEqual(t, fmt.Sprint(rows[1]["kenteken"]), "XY-987-Z")

	url := spy.last(t).URL()
	if !strings.HasSuffix(url, "/resource/m9d7-ebf2.json?handelsbenaming=GSX-R%201100") {
		t.Fatalf("url = %s", url)
	}
}

func TestGetMetadataReturnsAnObject(t *testing.T) {
	t.Parallel()

	spy := newSpy(jsonResponse(`{"id": "m9d7-ebf2", "name": "Test"}`))
	client := newSocrata(t, spy)

	metadata, err := client.GetMetadata(context.Background(), "m9d7-ebf2")
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, fmt.Sprint(metadata["id"]), "m9d7-ebf2")
	assertEqual(t, fmt.Sprint(metadata["name"]), "Test")

	if !strings.HasSuffix(spy.last(t).URL(), "/api/views/m9d7-ebf2.json") {
		t.Fatalf("url = %s", spy.last(t).URL())
	}
}

func TestGetMetadataRejectsAList(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(jsonResponse(`[]`)))

	_, err := client.GetMetadata(context.Background(), "m9d7-ebf2")

	assertKind(t, err, rdw.KindInvalidResponse)
}

func TestGetRowsRejectsAnObjectResponse(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(jsonResponse(`{"unexpected": true}`)))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	assertKind(t, err, rdw.KindInvalidResponse)
}

func TestGetRowsTreatsAnEmptyObjectAsNoRows(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(jsonResponse(`{}`)))

	rows, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(rows), 0)
}

func TestGetRowsRejectsNonObjectRows(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(jsonResponse(`[1, 2]`)))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	assertContains(t, mustKind(t, err, rdw.KindInvalidResponse).Message, "every Socrata row")
}

func TestSendsAppTokenAndUserAgentWhenConfigured(t *testing.T) {
	t.Parallel()

	spy := newSpy(rdw.NewResponse(200, "[]"))
	client := newSocrata(t, spy, rdw.WithAppToken("tok-abc"), rdw.WithUserAgent("custom-agent/2.1"))

	if _, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{}); err != nil {
		t.Fatal(err)
	}

	request := spy.last(t)

	for name, want := range map[string]string{
		"X-App-Token": "tok-abc",
		"User-Agent":  "custom-agent/2.1",
		"Accept":      "application/json",
	} {
		got, ok := request.Header(name)
		if !ok || got != want {
			t.Fatalf("header %s = %q, %v; want %q", name, got, ok, want)
		}
	}
}

func TestOmitsAppTokenHeaderWhenNotConfigured(t *testing.T) {
	t.Parallel()

	spy := newSpy(rdw.NewResponse(200, "[]"))
	client := newSocrata(t, spy)

	if _, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{}); err != nil {
		t.Fatal(err)
	}

	if _, ok := spy.last(t).Header("X-App-Token"); ok {
		t.Fatal("X-App-Token was sent")
	}
}

func TestTranslatesHTTP429ToARateLimitError(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(rdw.NewResponse(429, "slow down").WithHeader("Retry-After", "17")))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	if !rdw.IsRateLimit(err) {
		t.Fatalf("error = %v, want rate limit", err)
	}

	status, _ := rdw.StatusCode(err)
	assertEqual(t, status, 429)

	retryAfter, ok := rdw.RetryAfter(err)
	if !ok || retryAfter != 17*time.Second {
		t.Fatalf("RetryAfter = %v, %v", retryAfter, ok)
	}

	body, ok := mustKind(t, err, rdw.KindRateLimit).ResponseBody()
	if !ok || body != "slow down" {
		t.Fatalf("body = %q, %v", body, ok)
	}
}

func TestTranslatesOtherNon2xxToAnHTTPError(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(rdw.NewResponse(500, "boom")))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	rdwErr := mustKind(t, err, rdw.KindHTTP)
	assertEqual(t, rdwErr.Code, 500)
	assertEqual(t, rdwErr.Message, "RDW returned HTTP 500.")

	status, _ := rdw.StatusCode(err)
	assertEqual(t, status, 500)

	body, _ := rdwErr.ResponseBody()
	assertEqual(t, body, "boom")
}

func TestInvalidJSONResponseIsAnInvalidResponseError(t *testing.T) {
	t.Parallel()

	for _, body := range []string{"{not-json", `[] trailing`} {
		client := newSocrata(t, newSpy(jsonResponse(body)))

		_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

		assertKind(t, err, rdw.KindInvalidResponse)
	}
}

func TestTopLevelJSONScalarResponseIsAnInvalidResponseError(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(jsonResponse(`"unexpected"`)))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	assertContains(t, err.Error(), "JSON object or list")
}

func TestRetryAfterAcceptsAnHTTPDate(t *testing.T) {
	t.Parallel()

	date := time.Now().Add(30 * time.Second).UTC().Format("Mon, 02 Jan 2006 15:04:05 GMT")
	client := newSocrata(t, newSpy(rdw.NewResponse(429, "slow").WithHeader("Retry-After", date)))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	retryAfter, ok := rdw.RetryAfter(err)
	if !ok {
		t.Fatal("Retry-After was not parsed")
	}

	if retryAfter <= 0 || retryAfter > 60*time.Second {
		t.Fatalf("retry after = %v", retryAfter)
	}
}

func TestRetryAfterIsUnknownWhenTheHeaderIsMissingOrUnusable(t *testing.T) {
	t.Parallel()

	for _, header := range []string{"", "   ", "soon", "99999999999999999999999"} {
		response := rdw.NewResponse(429, "slow")
		if header != "" {
			response.WithHeader("Retry-After", header)
		}

		client := newSocrata(t, newSpy(response))

		_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

		if !rdw.IsRateLimit(err) {
			t.Fatalf("error = %v", err)
		}

		if _, ok := rdw.RetryAfter(err); ok {
			t.Fatalf("Retry-After %q was parsed", header)
		}
	}
}

func TestHugeRetryAfterSecondsAreClamped(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy(rdw.NewResponse(429, "").WithHeader("Retry-After", "9223372036854775807")))

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	retryAfter, ok := rdw.RetryAfter(err)
	if !ok || retryAfter <= 0 {
		t.Fatalf("RetryAfter = %v, %v", retryAfter, ok)
	}
}

func TestTransportFailuresAreReportedAsStatusZero(t *testing.T) {
	t.Parallel()

	client := newSocrata(t, newSpy())

	_, err := client.GetRows(context.Background(), "m9d7-ebf2", rdw.SoQLParams{})

	rdwErr := mustKind(t, err, rdw.KindTransport)
	assertEqual(t, rdwErr.Code, 0)

	status, ok := rdw.StatusCode(err)
	if !ok || status != 0 {
		t.Fatalf("StatusCode = %d, %v", status, ok)
	}

	if !errors.Is(err, rdw.ErrTransport) {
		t.Fatal("error does not match ErrTransport")
	}
}
