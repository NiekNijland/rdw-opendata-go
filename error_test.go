package rdw_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func TestErrorMessagesMatchThePHPAndRustPackages(t *testing.T) {
	t.Parallel()

	assertEqual(t, rdw.NewHTTPError(500, "x").Error(), "RDW returned HTTP 500.")
	assertEqual(t, rdw.NewRateLimitError(0, false, "").Error(), "RDW rate limit exceeded (HTTP 429).")
	assertEqual(t, rdw.NewTransportError(errBoom).Error(), "RDW request failed: boom")
	assertEqual(t, rdw.NewInvalidResponseError("bad").Error(), "bad")
}

func TestErrorsAreFoundThroughWrapping(t *testing.T) {
	t.Parallel()

	wrapped := fmt.Errorf("loading vehicle: %w", rdw.NewRateLimitError(3*time.Second, true, "slow"))

	if !rdw.IsRateLimit(wrapped) || !errors.Is(wrapped, rdw.ErrRateLimit) {
		t.Fatal("wrapped rate limit error was not recognised")
	}

	retryAfter, ok := rdw.RetryAfter(wrapped)
	assertEqual(t, ok, true)
	assertEqual(t, retryAfter, 3*time.Second)

	status, ok := rdw.StatusCode(wrapped)
	assertEqual(t, ok, true)
	assertEqual(t, status, 429)
}

func TestHelpersAreFalseForForeignErrors(t *testing.T) {
	t.Parallel()

	assertEqual(t, rdw.IsNotFound(errBoom), false)
	assertEqual(t, rdw.IsGone(errBoom), false)
	assertEqual(t, rdw.IsRateLimit(errBoom), false)

	if _, ok := rdw.RetryAfter(errBoom); ok {
		t.Fatal("foreign error has a retry-after")
	}

	if _, ok := rdw.StatusCode(errBoom); ok {
		t.Fatal("foreign error has a status code")
	}

	if _, ok := rdw.RetryAfter(rdw.NewHTTPError(500, "")); ok {
		t.Fatal("HTTP error has a retry-after")
	}
}

func TestSentinelMatchingFollowsTheHierarchy(t *testing.T) {
	t.Parallel()

	tests := []struct {
		err     *rdw.Error
		matches []error
		other   []error
	}{
		{
			rdw.NewHTTPError(500, ""),
			[]error{rdw.ErrHTTP},
			[]error{rdw.ErrNotFound, rdw.ErrClient, rdw.ErrRateLimit, rdw.ErrTransport},
		},
		{
			&rdw.Error{Kind: rdw.KindNotFound},
			[]error{rdw.ErrNotFound},
			[]error{rdw.ErrGone, rdw.ErrHTTP},
		},
		{
			&rdw.Error{Kind: rdw.KindGone},
			[]error{rdw.ErrNotFound, rdw.ErrGone},
			[]error{rdw.ErrClient},
		},
		{
			&rdw.Error{Kind: rdw.KindClient},
			[]error{rdw.ErrClient},
			[]error{rdw.ErrInvalidConfig, rdw.ErrNotFound},
		},
		{
			&rdw.Error{Kind: rdw.KindInvalidResponse},
			[]error{rdw.ErrInvalidResponse},
			[]error{rdw.ErrInvalidQuery},
		},
		{
			&rdw.Error{Kind: rdw.KindDatasetIDNotFound},
			[]error{rdw.ErrDatasetNotFound},
			[]error{rdw.ErrNotFound},
		},
		{
			&rdw.Error{Kind: rdw.KindInvalidQuery},
			[]error{rdw.ErrInvalidQuery},
			[]error{rdw.ErrInvalidSchema},
		},
		{
			&rdw.Error{Kind: rdw.KindInvalidSchema},
			[]error{rdw.ErrInvalidSchema},
			[]error{rdw.ErrMissingRelationKey},
		},
		{
			&rdw.Error{Kind: rdw.KindMissingRelationKey},
			[]error{rdw.ErrMissingRelationKey},
			[]error{rdw.ErrDatasetNotFound},
		},
	}

	for _, test := range tests {
		for _, target := range test.matches {
			if !errors.Is(test.err, target) {
				t.Fatalf("kind %d does not match %v", test.err.Kind, target)
			}
		}

		for _, target := range test.other {
			if errors.Is(test.err, target) {
				t.Fatalf("kind %d matches %v", test.err.Kind, target)
			}
		}
	}

	if errors.Is(&rdw.Error{Kind: rdw.KindHTTP}, errBoom) {
		t.Fatal("matched a foreign error")
	}
}

func TestResponseBodyIsOnlyAvailableForResponseErrors(t *testing.T) {
	t.Parallel()

	for _, kind := range []rdw.Kind{rdw.KindHTTP, rdw.KindNotFound, rdw.KindGone, rdw.KindRateLimit} {
		body, ok := (&rdw.Error{Kind: kind, Body: "b"}).ResponseBody()
		assertEqual(t, ok, true)
		assertEqual(t, body, "b")
	}

	for _, kind := range []rdw.Kind{
		rdw.KindClient, rdw.KindTransport, rdw.KindInvalidResponse, rdw.KindDatasetIDNotFound,
		rdw.KindDatasetNameNotFound, rdw.KindInvalidQuery, rdw.KindInvalidSchema, rdw.KindMissingRelationKey,
		rdw.Kind(0),
	} {
		if _, ok := (&rdw.Error{Kind: kind, Body: "b"}).ResponseBody(); ok {
			t.Fatalf("kind %d has a response body", kind)
		}
	}
}

func TestStatusCodeIsOnlyAvailableForHTTPishErrors(t *testing.T) {
	t.Parallel()

	for _, kind := range []rdw.Kind{
		rdw.KindHTTP, rdw.KindClient, rdw.KindRateLimit, rdw.KindNotFound, rdw.KindGone, rdw.KindTransport,
	} {
		if _, ok := rdw.StatusCode(&rdw.Error{Kind: kind, Code: 1}); !ok {
			t.Fatalf("kind %d has no status code", kind)
		}
	}

	for _, kind := range []rdw.Kind{
		rdw.KindInvalidResponse, rdw.KindDatasetIDNotFound, rdw.KindDatasetNameNotFound,
		rdw.KindInvalidQuery, rdw.KindInvalidSchema, rdw.KindMissingRelationKey, rdw.Kind(0),
	} {
		if _, ok := rdw.StatusCode(&rdw.Error{Kind: kind}); ok {
			t.Fatalf("kind %d has a status code", kind)
		}
	}
}

func TestTransportErrorsUnwrapToTheirCause(t *testing.T) {
	t.Parallel()

	err := rdw.NewTransportError(errBoom)

	if !errors.Is(err, errBoom) || !errors.Is(err, rdw.ErrTransport) {
		t.Fatal("transport error lost its cause")
	}
}
