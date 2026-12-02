package rdw

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/NiekNijland/rdw-opendata-go/data"
	"github.com/NiekNijland/rdw-opendata-go/internal/numtext"
)

const datetimeLayout = "2006-01-02T15:04:05.000"

// Values converts a typed slice to the []any that the variadic query builder
// methods take, for example WhereIn(field, Values(plates)...).
func Values[T any](values []T) []any {
	converted := make([]any, len(values))
	for index, value := range values {
		converted[index] = value
	}

	return converted
}

func quoteString(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// encodeValue turns a Go value into a SoQL literal.
//
// Strings are quoted and escaped, integers and finite floats are emitted
// verbatim, time.Time values are normalized to UTC and serialized as Socrata
// datetime literals. Booleans become 'Ja' / 'Nee' on boolean typed fields and
// true / false elsewhere.
func encodeValue(cast data.CastType, value any) (string, error) {
	switch typed := value.(type) {
	case string:
		return quoteString(typed), nil
	case bool:
		if cast == data.CastBoolean {
			if typed {
				return quoteString("Ja"), nil
			}

			return quoteString("Nee"), nil
		}

		return strconv.FormatBool(typed), nil
	case time.Time:
		return quoteString(typed.UTC().Format(datetimeLayout)), nil
	case float32:
		return encodeFloat(float64(typed))
	case float64:
		return encodeFloat(typed)
	default:
		if text, ok := numtext.Integer(value); ok {
			return text, nil
		}

		return "", newInvalidQueryError(fmt.Sprintf("where() does not accept values of type %T.", value))
	}
}

func encodeFloat(number float64) (string, error) {
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return "", newInvalidQueryError("where() does not accept NAN or INF.")
	}

	return strconv.FormatFloat(number, 'f', -1, 64), nil
}
