package numtext_test

import (
	"testing"

	"github.com/NiekNijland/rdw-opendata-go/internal/numtext"
)

func TestIntegerRendersEveryIntegerKind(t *testing.T) {
	t.Parallel()

	values := []any{int(7), int8(7), int16(7), int32(7), int64(7), uint(7), uint8(7), uint16(7), uint32(7), uint64(7)}

	for _, value := range values {
		text, ok := numtext.Integer(value)
		if !ok || text != "7" {
			t.Fatalf("Integer(%T) = %q, %v", value, text, ok)
		}
	}
}

func TestIntegerRejectsEverythingElse(t *testing.T) {
	t.Parallel()

	for _, value := range []any{"7", 7.0, nil, true} {
		if _, ok := numtext.Integer(value); ok {
			t.Fatalf("Integer(%T) was accepted", value)
		}
	}
}
