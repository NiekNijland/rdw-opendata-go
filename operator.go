package rdw

import "fmt"

// Operator is a comparison operator accepted by QueryBuilder.WhereOp.
type Operator uint8

// The supported operators.
const (
	// OperatorEqual is "=".
	OperatorEqual Operator = iota + 1
	// OperatorNotEqual is "!=".
	OperatorNotEqual
	// OperatorNotEqualAlt is "<>".
	OperatorNotEqualAlt
	// OperatorLessThan is "<".
	OperatorLessThan
	// OperatorLessThanOrEqual is "<=".
	OperatorLessThanOrEqual
	// OperatorGreaterThan is ">".
	OperatorGreaterThan
	// OperatorGreaterThanOrEqual is ">=".
	OperatorGreaterThanOrEqual
	// OperatorLike is "LIKE".
	OperatorLike
	// OperatorNotLike is "NOT LIKE".
	OperatorNotLike
)

const allowedOperators = "=, !=, <>, <, <=, >, >=, LIKE, NOT LIKE"

// String returns the SoQL spelling of the operator.
func (o Operator) String() string {
	switch o {
	case OperatorEqual:
		return "="
	case OperatorNotEqual:
		return "!="
	case OperatorNotEqualAlt:
		return "<>"
	case OperatorLessThan:
		return "<"
	case OperatorLessThanOrEqual:
		return "<="
	case OperatorGreaterThan:
		return ">"
	case OperatorGreaterThanOrEqual:
		return ">="
	case OperatorLike:
		return "LIKE"
	case OperatorNotLike:
		return "NOT LIKE"
	default:
		return ""
	}
}

// ParseOperator parses the SoQL spelling of an operator.
//
// It returns an error matching ErrInvalidQuery for anything else.
func ParseOperator(text string) (Operator, error) {
	for operator := OperatorEqual; operator <= OperatorNotLike; operator++ {
		if operator.String() == text {
			return operator, nil
		}
	}

	return 0, newInvalidQueryError(fmt.Sprintf("Operator %q is not allowed; use one of: %s.", text, allowedOperators))
}

// SortDirection is the sort direction for QueryBuilder.OrderBy.
type SortDirection uint8

// The sort directions.
const (
	// Asc is ascending, the SoQL default.
	Asc SortDirection = iota
	// Desc is descending.
	Desc
)

// String returns the SoQL keyword.
func (d SortDirection) String() string {
	if d == Desc {
		return "DESC"
	}

	return "ASC"
}
