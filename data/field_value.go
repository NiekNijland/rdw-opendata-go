package data

import "time"

// FieldKind tells which member of a FieldValue is set.
type FieldKind uint8

// The kinds of FieldValue.
const (
	// KindNull is a missing, empty or uncastable value.
	KindNull FieldKind = iota
	// KindString is a string or decimal.
	KindString
	// KindInteger is an integer.
	KindInteger
	// KindBoolean is a Ja/Nee indicator.
	KindBoolean
	// KindDate is a calendar date at midnight UTC.
	KindDate
)

// FieldValue is a cast value of any type, as returned by the query builder's Pluck.
//
// The zero value is Null.
type FieldValue struct {
	// Date is set when Kind is KindDate.
	Date time.Time
	// Text is set when Kind is KindString.
	Text string
	// Integer is set when Kind is KindInteger.
	Integer int64
	// Kind tells which member is set.
	Kind FieldKind
	// Boolean is set when Kind is KindBoolean.
	Boolean bool
}

// Null returns the missing value.
func Null() FieldValue {
	return FieldValue{}
}

// Text returns a string value.
func Text(value string) FieldValue {
	return FieldValue{Kind: KindString, Text: value}
}

// Integer returns an integer value.
func Integer(value int64) FieldValue {
	return FieldValue{Kind: KindInteger, Integer: value}
}

// Boolean returns a boolean value.
func Boolean(value bool) FieldValue {
	return FieldValue{Kind: KindBoolean, Boolean: value}
}

// Date returns a date value.
func Date(value time.Time) FieldValue {
	return FieldValue{Kind: KindDate, Date: value}
}

// IsNull reports whether the value is missing.
func (v FieldValue) IsNull() bool {
	return v.Kind == KindNull
}

// Equal reports whether both values have the same kind and content.
func (v FieldValue) Equal(other FieldValue) bool {
	if v.Kind != other.Kind {
		return false
	}

	switch v.Kind {
	case KindNull:
		return true
	case KindString:
		return v.Text == other.Text
	case KindInteger:
		return v.Integer == other.Integer
	case KindBoolean:
		return v.Boolean == other.Boolean
	case KindDate:
		return v.Date.Equal(other.Date)
	default:
		return false
	}
}
