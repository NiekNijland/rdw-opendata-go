package rdw

import (
	"fmt"
	"slices"

	"github.com/NiekNijland/rdw-opendata-go/data"
)

// ValueVocabulary is the optional vocabulary attached to a FieldDescriptor.
//
// It lets consumers discover the values a field accepts without a round trip
// to the live API. The library never enforces a vocabulary while hydrating:
// RDW occasionally introduces new values and a strict cast would turn that
// into a crash. Exhaustive is a hint, not a contract.
type ValueVocabulary struct {
	// Values is a non-empty list of values.
	Values []string
	// Exhaustive is true when Values is the complete known set, false when it
	// is a representative sample of an open value space.
	Exhaustive bool
}

// NewValueVocabulary validates and returns a vocabulary.
//
// It returns an error matching ErrInvalidSchema when values is empty.
func NewValueVocabulary(values []string, exhaustive bool) (ValueVocabulary, error) {
	if len(values) == 0 {
		return ValueVocabulary{}, newInvalidSchemaError("ValueVocabulary requires at least one value.")
	}

	return ValueVocabulary{Values: slices.Clone(values), Exhaustive: exhaustive}, nil
}

// FieldDescriptor maps a single RDW field to its public-facing representation.
type FieldDescriptor struct {
	// Vocabulary lists accepted or example values. It carries no runtime enforcement.
	Vocabulary *ValueVocabulary
	// RDWKey is the Dutch snake_case field name, for example handelsbenaming.
	RDWKey string
	// Variant is the PascalCase field name, for example CommercialName.
	Variant string
	// Property is the snake_case record property, for example commercial_name.
	Property string
	// Cast is how the raw payload value is transformed during hydration.
	Cast data.CastType
}

// IsExposed reports whether the field is part of the public API.
func (f FieldDescriptor) IsExposed() bool {
	return f.Cast != data.CastExcluded
}

// DatasetSchema is the full curated field map for a dataset.
//
// A schema lists every metadata field once. Fields with data.CastExcluded are
// intentionally hidden from the public API but still tracked so generation can
// fail loudly when RDW introduces an unrecognized field.
type DatasetSchema struct {
	// Record is the name of the record struct.
	Record string
	// Fields lists every field in the dataset.
	Fields []FieldDescriptor
	// DatasetID is the dataset this schema describes.
	DatasetID DatasetID
}

// ExposedFields returns the fields that are part of the public API.
func (s *DatasetSchema) ExposedFields() []FieldDescriptor {
	return slices.DeleteFunc(slices.Clone(s.Fields), func(field FieldDescriptor) bool {
		return !field.IsExposed()
	})
}

// FieldsWithVocabulary returns the exposed fields that carry an explicit vocabulary.
func (s *DatasetSchema) FieldsWithVocabulary() []FieldDescriptor {
	return slices.DeleteFunc(s.ExposedFields(), func(field FieldDescriptor) bool {
		return field.Vocabulary == nil
	})
}

// FindByRDWKey finds a field by its RDW key.
func (s *DatasetSchema) FindByRDWKey(rdwKey string) (FieldDescriptor, bool) {
	for _, field := range s.Fields {
		if field.RDWKey == rdwKey {
			return field, true
		}
	}

	return FieldDescriptor{}, false
}

// FindByVariant finds a field by its variant name.
func (s *DatasetSchema) FindByVariant(variant string) (FieldDescriptor, bool) {
	for _, field := range s.Fields {
		if field.Variant == variant {
			return field, true
		}
	}

	return FieldDescriptor{}, false
}

// Validate checks that no RDW key or variant name appears twice.
//
// It returns an error matching ErrInvalidSchema when a key or variant is duplicated.
func (s *DatasetSchema) Validate() error {
	keys := make(map[string]struct{}, len(s.Fields))
	variants := make(map[string]struct{}, len(s.Fields))

	for _, field := range s.Fields {
		if _, seen := keys[field.RDWKey]; seen {
			return newInvalidSchemaError(
				fmt.Sprintf("Duplicate rdwKey %q in dataset %q.", field.RDWKey, s.DatasetID.String()),
			)
		}

		keys[field.RDWKey] = struct{}{}

		if _, seen := variants[field.Variant]; seen {
			return newInvalidSchemaError(
				fmt.Sprintf("Duplicate enumCase %q in dataset %q.", field.Variant, s.DatasetID.String()),
			)
		}

		variants[field.Variant] = struct{}{}
	}

	return nil
}

// SchemaRegistry is the entry point for anything that needs to reason about
// dataset shapes at runtime, for example in an LLM driven natural language to
// SoQL pipeline.
type SchemaRegistry struct{}

// NewSchemaRegistry creates the registry.
func NewSchemaRegistry() SchemaRegistry {
	return SchemaRegistry{}
}

// Get returns the schema of one dataset, or nil for an unknown id.
func (SchemaRegistry) Get(id DatasetID) *DatasetSchema {
	return schemaOf(id)
}

// All returns every dataset schema, in the order of DatasetIDs.
func (SchemaRegistry) All() []*DatasetSchema {
	ids := DatasetIDs()
	schemas := make([]*DatasetSchema, 0, len(ids))

	for _, id := range ids {
		schemas = append(schemas, schemaOf(id))
	}

	return schemas
}

type fieldInfo struct {
	rdwKey string
	name   string
	cast   data.CastType
}

func lookupField(table []fieldInfo, index uint8) fieldInfo {
	if int(index) >= len(table) {
		return fieldInfo{}
	}

	return table[index]
}
