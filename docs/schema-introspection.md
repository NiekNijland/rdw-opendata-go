---
title: Schema introspection
weight: 9
---

`SchemaRegistry` is the entry point for anything that needs to reason about dataset shapes at runtime, for example an LLM driven natural language to SoQL pipeline that has to know which fields exist, how they are typed and which values they accept.

```go
schema := rdw.NewSchemaRegistry().Get(rdw.DatasetRegisteredVehicles)

for _, field := range schema.ExposedFields() {
	// field.Variant  : "CommercialName"
	// field.RDWKey   : "handelsbenaming"
	// field.Property : "commercial_name"
	// field.Cast     : data.CastType
	// field.Vocabulary: *rdw.ValueVocabulary, nil when there is none
	fmt.Println(field.Variant, field.RDWKey, field.Property, field.Cast)
}

for _, field := range schema.FieldsWithVocabulary() {
	// field.Vocabulary.Values     : []string
	// field.Vocabulary.Exhaustive : true means the full known set, false means examples
	fmt.Println(field.Variant, field.Vocabulary.Values, field.Vocabulary.Exhaustive)
}
```

`Exhaustive: true` marks small Dutch code lists (vehicle type, colors) whose full set is known. `Exhaustive: false` marks fields like brand and commercial name where the list is too large to enumerate and consumers get a curated sample to anchor prompts or autocompletion. Build your own with `rdw.NewValueVocabulary(values, exhaustive)`, which rejects an empty list.

The library never enforces a vocabulary while hydrating: RDW occasionally introduces new values and a strict cast would turn that into a crash. Treat `Exhaustive` as a hint, not a contract.

The registry returns the static schema, so treat it as read-only. `schema.Validate()` checks that no RDW key or variant name appears twice.
