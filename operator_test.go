package rdw_test

import (
	"testing"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func TestSortDirectionSpelling(t *testing.T) {
	t.Parallel()

	assertEqual(t, rdw.Asc.String(), "ASC")
	assertEqual(t, rdw.Desc.String(), "DESC")
	assertEqual(t, rdw.SortDirection(0).String(), "ASC")
}

func FuzzParseOperator(f *testing.F) {
	for _, seed := range []string{"=", "!=", "<>", "NOT LIKE", "", "); DROP"} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, text string) {
		operator, err := rdw.ParseOperator(text)
		if err != nil {
			return
		}

		if operator.String() != text {
			t.Fatalf("ParseOperator(%q) = %q", text, operator)
		}
	})
}
