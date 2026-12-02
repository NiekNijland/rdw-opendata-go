package data

import (
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/NiekNijland/rdw-opendata-go/internal/numtext"
)

const asciiWhitespace = " \t\n\r\v\f"

// Cast casts a raw value according to cast. Missing values and empty strings
// are always Null.
func Cast(cast CastType, raw any) FieldValue {
	switch cast {
	case CastString, CastDecimal:
		if text := ToString(raw); text != nil {
			return Text(*text)
		}
	case CastInteger:
		if number := ToInteger(raw); number != nil {
			return Integer(*number)
		}
	case CastBoolean:
		if flag := ToBoolean(raw); flag != nil {
			return Boolean(*flag)
		}
	case CastCalendarDate:
		if date := ToCalendarDate(raw); date != nil {
			return Date(*date)
		}
	case CastNumericDate:
		if date := ToNumericDate(raw); date != nil {
			return Date(*date)
		}
	case CastExcluded:
		return Null()
	}

	return Null()
}

func isMissing(raw any) bool {
	switch value := raw.(type) {
	case nil:
		return true
	case string:
		return value == ""
	default:
		return false
	}
}

func scalarText(raw any) (string, bool) {
	switch value := raw.(type) {
	case string:
		return value, true
	case json.Number:
		return numberText(value), true
	case bool:
		if value {
			return "1", true
		}

		return "", true
	case float32:
		return floatText(float64(value)), true
	case float64:
		return floatText(value), true
	default:
		return numtext.Integer(raw)
	}
}

func numberText(number json.Number) string {
	text := number.String()
	if _, err := strconv.ParseInt(text, 10, 64); err == nil {
		return text
	}

	if _, err := strconv.ParseUint(text, 10, 64); err == nil {
		return text
	}

	float, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return text
	}

	return floatText(float)
}

func floatText(float float64) string {
	text := strconv.FormatFloat(float, 'f', -1, 64)
	if !strings.Contains(text, ".") && !math.IsInf(float, 0) && !math.IsNaN(float) {
		return text + ".0"
	}

	return text
}

// ToString casts to a string. Scalars are stringified, arrays and objects
// become nil.
func ToString(raw any) *string {
	if isMissing(raw) {
		return nil
	}

	text, ok := scalarText(raw)
	if !ok {
		return nil
	}

	return &text
}

// ToInteger casts to an integer. Numeric strings and floats are truncated,
// anything else becomes nil.
func ToInteger(raw any) *int64 {
	if isMissing(raw) {
		return nil
	}

	var result int64

	switch value := raw.(type) {
	case json.Number:
		parsed, ok := parseInteger(value.String())
		if !ok {
			return nil
		}

		result = parsed
	case string:
		parsed, ok := parseInteger(strings.Trim(value, asciiWhitespace))
		if !ok {
			return nil
		}

		result = parsed
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		text, _ := scalarText(value)

		parsed, ok := parseInteger(text)
		if !ok {
			return nil
		}

		result = parsed
	default:
		return nil
	}

	return &result
}

func parseInteger(text string) (int64, bool) {
	if number, err := strconv.ParseInt(text, 10, 64); err == nil {
		return number, true
	}

	if _, err := strconv.ParseUint(text, 10, 64); err == nil {
		return math.MaxInt64, true
	}

	if strings.ContainsAny(text, "xX_pP") {
		return 0, false
	}

	float, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsInf(float, 0) || math.IsNaN(float) {
		return 0, false
	}

	return truncateFloat(float), true
}

func truncateFloat(float float64) int64 {
	switch {
	case float >= math.MaxInt64:
		return math.MaxInt64
	case float <= math.MinInt64:
		return math.MinInt64
	default:
		return int64(float)
	}
}

// ToBoolean casts the Ja/Nee pair (case-insensitive) to a boolean.
func ToBoolean(raw any) *bool {
	if isMissing(raw) {
		return nil
	}

	text, ok := scalarText(raw)
	if !ok {
		return nil
	}

	var flag bool

	switch asciiLower(text) {
	case "ja":
		flag = true
	case "nee":
		flag = false
	default:
		return nil
	}

	return &flag
}

func asciiLower(text string) string {
	return strings.Map(func(r rune) rune {
		if r >= 'A' && r <= 'Z' {
			return r + ('a' - 'A')
		}

		return r
	}, text)
}

// ToCalendarDate casts a Socrata calendar_date to midnight UTC.
//
// The value arrives as 2024-05-16 or 2024-05-16T00:00:00.000. Only the first
// ten characters matter. Anything that is not an exact Y-m-d, including
// out-of-range days such as 2024-02-30, becomes nil.
func ToCalendarDate(raw any) *time.Time {
	if isMissing(raw) {
		return nil
	}

	text, ok := scalarText(raw)
	if !ok || len(text) < 10 {
		return nil
	}

	datePart := text[:10]
	for index := range len(datePart) {
		character := datePart[index]
		if index == 4 || index == 7 {
			if character != '-' {
				return nil
			}

			continue
		}

		if character < '0' || character > '9' {
			return nil
		}
	}

	return midnightUTC(datePart[:4], datePart[5:7], datePart[8:10])
}

// ToNumericDate casts an eight digit YYYYMMDD value to midnight UTC.
func ToNumericDate(raw any) *time.Time {
	if isMissing(raw) {
		return nil
	}

	text, ok := scalarText(raw)
	if !ok || len(text) != 8 {
		return nil
	}

	for index := range len(text) {
		if text[index] < '0' || text[index] > '9' {
			return nil
		}
	}

	return midnightUTC(text[:4], text[4:6], text[6:8])
}

func midnightUTC(year, month, day string) *time.Time {
	y, errYear := strconv.Atoi(year)
	m, errMonth := strconv.Atoi(month)
	d, errDay := strconv.Atoi(day)

	if errYear != nil || errMonth != nil || errDay != nil {
		return nil
	}

	date := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
	if date.Year() != y || int(date.Month()) != m || date.Day() != d {
		return nil
	}

	return &date
}
