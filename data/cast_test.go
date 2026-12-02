package data_test

import (
	"encoding/json"
	"math"
	"testing"
	"time"

	"github.com/NiekNijland/rdw-opendata-go/data"
)

func may16Midnight() data.FieldValue {
	return data.Date(time.Date(2024, time.May, 16, 0, 0, 0, 0, time.UTC))
}

func assertCast(t *testing.T, cast data.CastType, raw any, want data.FieldValue) {
	t.Helper()

	got := data.Cast(cast, raw)
	if !got.Equal(want) {
		t.Fatalf("Cast(%v, %#v) = %+v, want %+v", cast, raw, got, want)
	}
}

func TestNilAndEmptyStringBecomeNullForAnyType(t *testing.T) {
	t.Parallel()

	for _, cast := range data.CastTypes() {
		for _, raw := range []any{nil, "", map[string]any{}} {
			assertCast(t, cast, raw, data.Null())
		}
	}
}

func TestStringCast(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastString, "hello", data.Text("hello"))
	assertCast(t, data.CastString, json.Number("42"), data.Text("42"))
	assertCast(t, data.CastString, 42, data.Text("42"))
	assertCast(t, data.CastString, true, data.Text("1"))
	assertCast(t, data.CastString, false, data.Text(""))
	assertCast(t, data.CastString, json.Number("5.0"), data.Text("5.0"))
	assertCast(t, data.CastString, json.Number("1e3"), data.Text("1000.0"))
	assertCast(t, data.CastString, 1.5, data.Text("1.5"))
	assertCast(t, data.CastString, float32(2), data.Text("2.0"))
	assertCast(t, data.CastString, []any{"a"}, data.Null())
}

func TestScalarNumberKindsAreStringified(t *testing.T) {
	t.Parallel()

	values := []any{
		int8(7), int16(7), int32(7), int64(7), uint(7), uint8(7), uint16(7), uint32(7), uint64(7),
	}

	for _, value := range values {
		assertCast(t, data.CastString, value, data.Text("7"))
		assertCast(t, data.CastInteger, value, data.Integer(7))
	}
}

func TestIntegerCast(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastInteger, "1050", data.Integer(1050))
	assertCast(t, data.CastInteger, "0", data.Integer(0))
	assertCast(t, data.CastInteger, json.Number("7"), data.Integer(7))
	assertCast(t, data.CastInteger, 7.9, data.Integer(7))
	assertCast(t, data.CastInteger, "12.9", data.Integer(12))
	assertCast(t, data.CastInteger, "-12.9", data.Integer(-12))
	assertCast(t, data.CastInteger, " \t12\n", data.Integer(12))
	assertCast(t, data.CastInteger, "+5", data.Integer(5))
	assertCast(t, data.CastInteger, json.Number("1e3"), data.Integer(1000))
	assertCast(t, data.CastInteger, "not-a-number", data.Null())
	assertCast(t, data.CastInteger, "0x10", data.Null())
	assertCast(t, data.CastInteger, "1_000", data.Null())
	assertCast(t, data.CastInteger, "inf", data.Null())
	assertCast(t, data.CastInteger, "NaN", data.Null())
	assertCast(t, data.CastInteger, "1e999", data.Null())
	assertCast(t, data.CastInteger, true, data.Null())
	assertCast(t, data.CastInteger, []any{}, data.Null())
}

func TestIntegerCastSaturates(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastInteger, "18446744073709551615", data.Integer(math.MaxInt64))
	assertCast(t, data.CastInteger, uint64(math.MaxUint64), data.Integer(math.MaxInt64))
	assertCast(t, data.CastInteger, "1e30", data.Integer(math.MaxInt64))
	assertCast(t, data.CastInteger, "-1e30", data.Integer(math.MinInt64))
}

func TestDecimalCastKeepsString(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastDecimal, "16890.50", data.Text("16890.50"))
	assertCast(t, data.CastDecimal, "0.00000000000001", data.Text("0.00000000000001"))
}

func TestBooleanCast(t *testing.T) {
	t.Parallel()

	tests := map[string]data.FieldValue{
		"Ja":        data.Boolean(true),
		"ja":        data.Boolean(true),
		"JA":        data.Boolean(true),
		"Nee":       data.Boolean(false),
		"nee":       data.Boolean(false),
		"Misschien": data.Null(),
		"1":         data.Null(),
	}

	for input, want := range tests {
		assertCast(t, data.CastBoolean, input, want)
	}

	assertCast(t, data.CastBoolean, []any{}, data.Null())
}

func TestCalendarDateParsesISOPayloadToMidnightUTC(t *testing.T) {
	t.Parallel()

	got := data.Cast(data.CastCalendarDate, "2024-05-16T00:00:00.000")

	assertCast(t, data.CastCalendarDate, "2024-05-16T00:00:00.000", may16Midnight())

	if got.Date.Format(time.RFC3339) != "2024-05-16T00:00:00Z" || got.Date.Location() != time.UTC {
		t.Fatalf("date = %v", got.Date)
	}
}

func TestCalendarDateAcceptsPlainYMDInput(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastCalendarDate, "2024-05-16", may16Midnight())
}

func TestCalendarDateRejectsGarbage(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"not-a-date", "abc", "20240516xx", "2024/05/16", "2024-05-1x", "é2024-05-16"} {
		assertCast(t, data.CastCalendarDate, input, data.Null())
	}

	assertCast(t, data.CastCalendarDate, []any{}, data.Null())
}

func TestCalendarDateRejectsOverflowingDates(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastCalendarDate, "2024-02-30", data.Null())
	assertCast(t, data.CastCalendarDate, "2024-13-01", data.Null())
	assertCast(t, data.CastCalendarDate, "2024-00-10", data.Null())
}

func TestNumericDateParsesYMD(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastNumericDate, "20240516", may16Midnight())
	assertCast(t, data.CastNumericDate, json.Number("20240516"), may16Midnight())
}

func TestNumericDateRejectsNonEightDigitStrings(t *testing.T) {
	t.Parallel()

	for _, input := range []string{"20240516T", "202405", "YYYYMMDD", "2024051x"} {
		assertCast(t, data.CastNumericDate, input, data.Null())
	}

	assertCast(t, data.CastNumericDate, []any{}, data.Null())
}

func TestNumericDateRejectsOverflowingDates(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastNumericDate, "20240230", data.Null())
	assertCast(t, data.CastNumericDate, "20241301", data.Null())
}

func TestExcludedAlwaysReturnsNull(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastExcluded, "anything", data.Null())
}

func TestUnknownCastTypeReturnsNull(t *testing.T) {
	t.Parallel()

	assertCast(t, data.CastType(0), "anything", data.Null())
}

func TestCastTypesUseTheOverrideFileSpelling(t *testing.T) {
	t.Parallel()

	want := []string{"string", "integer", "decimal", "boolean", "calendar_date", "numeric_date", "excluded"}

	for index, cast := range data.CastTypes() {
		if cast.String() != want[index] {
			t.Fatalf("%d: %q, want %q", index, cast.String(), want[index])
		}
	}

	if data.CastType(0).String() != "" {
		t.Fatal("unknown cast type has a name")
	}
}

func TestFieldValueEquality(t *testing.T) {
	t.Parallel()

	now := time.Now()

	equal := [][2]data.FieldValue{
		{data.Null(), data.FieldValue{}},
		{data.Text("a"), data.Text("a")},
		{data.Integer(1), data.Integer(1)},
		{data.Boolean(true), data.Boolean(true)},
		{data.Date(now), data.Date(now.UTC())},
	}

	for _, pair := range equal {
		if !pair[0].Equal(pair[1]) {
			t.Fatalf("%+v != %+v", pair[0], pair[1])
		}
	}

	different := [][2]data.FieldValue{
		{data.Text("a"), data.Text("b")},
		{data.Integer(1), data.Integer(2)},
		{data.Boolean(true), data.Boolean(false)},
		{data.Date(now), data.Date(now.Add(time.Hour))},
		{data.Text("1"), data.Integer(1)},
		{data.FieldValue{Kind: data.FieldKind(99)}, data.FieldValue{Kind: data.FieldKind(99)}},
	}

	for _, pair := range different {
		if pair[0].Equal(pair[1]) {
			t.Fatalf("%+v == %+v", pair[0], pair[1])
		}
	}

	if !data.Null().IsNull() || data.Text("").IsNull() {
		t.Fatal("IsNull is wrong")
	}
}

func FuzzCast(f *testing.F) {
	for _, seed := range []string{"", "1050", "12.9", "Ja", "2024-05-16T00:00:00.000", "20240516", "0x10", "1e999", "é"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input string) {
		for _, cast := range data.CastTypes() {
			value := data.Cast(cast, input)

			if value.Kind == data.KindDate && value.Date.Location() != time.UTC {
				t.Fatalf("date for %q is not UTC", input)
			}
		}

		if input == "" && !data.Cast(data.CastString, input).IsNull() {
			t.Fatal("empty string must be null")
		}
	})
}
