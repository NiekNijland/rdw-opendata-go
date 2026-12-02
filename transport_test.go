package rdw_test

import (
	"slices"
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func plainRequest(query ...rdw.Pair) *rdw.Request {
	return &rdw.Request{
		BaseURL: "https://opendata.rdw.nl/",
		Path:    "resource/m9d7-ebf2.json",
		Query:   query,
		Headers: []rdw.Pair{{Name: "X-App-Token", Value: "abc"}},
	}
}

func TestURLPercentEncodesKeysAndValues(t *testing.T) {
	t.Parallel()

	got := plainRequest(rdw.Pair{Name: "$where", Value: "merk = 'A&B'"}).URL()

	assertEqual(t, got, "https://opendata.rdw.nl/resource/m9d7-ebf2.json?%24where=merk%20%3D%20%27A%26B%27")
}

func TestURLWithoutAQueryHasNoQuestionMark(t *testing.T) {
	t.Parallel()

	assertEqual(t, plainRequest().URL(), "https://opendata.rdw.nl/resource/m9d7-ebf2.json")
}

func TestHeadersAreLookedUpCaseInsensitively(t *testing.T) {
	t.Parallel()

	value, ok := plainRequest().Header("x-app-token")
	if !ok || value != "abc" {
		t.Fatalf("request header = %q, %v", value, ok)
	}

	response := rdw.NewResponse(429, "").WithHeader("Retry-After", "3")

	value, ok = response.Header("retry-after")
	if !ok || value != "3" {
		t.Fatalf("response header = %q, %v", value, ok)
	}

	if _, ok := response.Header("missing"); ok {
		t.Fatal("missing header was found")
	}
}

func TestQueryValueReturnsTheFirstMatch(t *testing.T) {
	t.Parallel()

	request := plainRequest(rdw.Pair{Name: "a", Value: "1"}, rdw.Pair{Name: "a", Value: "2"})

	value, ok := request.QueryValue("a")
	if !ok || value != "1" {
		t.Fatalf("QueryValue = %q, %v", value, ok)
	}

	if _, ok := request.QueryValue("b"); ok {
		t.Fatal("missing parameter was found")
	}
}

func TestSoQLParamsKeepInsertionOrderAndReplaceDuplicates(t *testing.T) {
	t.Parallel()

	params := rdw.NewSoQLParams(rdw.Pair{Name: "$b", Value: "1"}, rdw.Pair{Name: "$a", Value: "2"}).
		Insert("$b", "3")

	assertEqual(t, params.Len(), 2)
	assertEqual(t, params.IsEmpty(), false)

	var got []rdw.Pair
	for key, value := range params.All() {
		got = append(got, rdw.Pair{Name: key, Value: value})
	}

	want := []rdw.Pair{{Name: "$b", Value: "3"}, {Name: "$a", Value: "2"}}
	if !slices.Equal(got, want) {
		t.Fatalf("pairs = %v, want %v", got, want)
	}

	params = params.Remove("$b")

	if _, ok := params.Get("$b"); ok {
		t.Fatal("removed parameter is still set")
	}
}

func TestSoQLParamsAllCanBeStoppedEarly(t *testing.T) {
	t.Parallel()

	params := rdw.NewSoQLParams(rdw.Pair{Name: "a", Value: "1"}, rdw.Pair{Name: "b", Value: "2"})

	count := 0

	for range params.All() {
		count++

		break
	}

	assertEqual(t, count, 1)
}

func TestSoQLParamsAreImmutable(t *testing.T) {
	t.Parallel()

	original := rdw.NewSoQLParams(rdw.Pair{Name: "a", Value: "1"})
	changed := original.Insert("a", "2")
	extended := original.Insert("b", "3")
	removed := original.Remove("a")

	assertParam(t, original, "a", "1")
	assertParam(t, changed, "a", "2")
	assertEqual(t, original.Len(), 1)
	assertEqual(t, extended.Len(), 2)
	assertEqual(t, removed.IsEmpty(), true)
	assertEqual(t, original.IsEmpty(), false)
}
