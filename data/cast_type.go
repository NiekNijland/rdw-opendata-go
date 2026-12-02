package data

// CastType describes how an RDW field is transformed before it reaches the
// consumer.
//
// Decimals stay as strings by design to avoid silent precision loss.
// Excluded fields are intentionally hidden from the public API.
type CastType uint8

// The supported cast types.
const (
	// CastString is text.
	CastString CastType = iota + 1
	// CastInteger is a 64-bit integer.
	CastInteger
	// CastDecimal is a decimal number kept as text.
	CastDecimal
	// CastBoolean is a Ja/Nee indicator.
	CastBoolean
	// CastCalendarDate is a YYYY-MM-DD or YYYY-MM-DDT00:00:00.000 date, at midnight UTC.
	CastCalendarDate
	// CastNumericDate is a YYYYMMDD date, at midnight UTC.
	CastNumericDate
	// CastExcluded is tracked in the schema but hidden from the public API.
	CastExcluded
)

// CastTypes returns every cast type.
func CastTypes() []CastType {
	return []CastType{
		CastString,
		CastInteger,
		CastDecimal,
		CastBoolean,
		CastCalendarDate,
		CastNumericDate,
		CastExcluded,
	}
}

// String returns the snake_case name used in the schema override files.
func (c CastType) String() string {
	switch c {
	case CastString:
		return "string"
	case CastInteger:
		return "integer"
	case CastDecimal:
		return "decimal"
	case CastBoolean:
		return "boolean"
	case CastCalendarDate:
		return "calendar_date"
	case CastNumericDate:
		return "numeric_date"
	case CastExcluded:
		return "excluded"
	default:
		return ""
	}
}
