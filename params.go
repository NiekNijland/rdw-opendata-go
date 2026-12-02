package rdw

import (
	"iter"
	"slices"
)

// SoQLParams holds the query parameters ($select, $where, $order and so on) as
// they are sent to Socrata.
//
// It is an immutable value that keeps insertion order. Inserting an existing
// key replaces its value. The zero value is an empty list.
type SoQLParams struct {
	entries []Pair
}

// NewSoQLParams returns a list with the given pairs. A repeated name replaces
// the earlier value.
func NewSoQLParams(pairs ...Pair) SoQLParams {
	var params SoQLParams
	for _, pair := range pairs {
		params = params.Insert(pair.Name, pair.Value)
	}

	return params
}

// Insert returns a copy with a parameter set, replacing an existing one with
// the same key.
func (p SoQLParams) Insert(key, value string) SoQLParams {
	entries := slices.Clone(p.entries)

	for index := range entries {
		if entries[index].Name == key {
			entries[index].Value = value

			return SoQLParams{entries: entries}
		}
	}

	return SoQLParams{entries: append(entries, Pair{Name: key, Value: value})}
}

// Remove returns a copy without a parameter.
func (p SoQLParams) Remove(key string) SoQLParams {
	return SoQLParams{entries: slices.DeleteFunc(slices.Clone(p.entries), func(entry Pair) bool {
		return entry.Name == key
	})}
}

// Get returns the value of a parameter.
func (p SoQLParams) Get(key string) (string, bool) {
	for _, entry := range p.entries {
		if entry.Name == key {
			return entry.Value, true
		}
	}

	return "", false
}

// IsEmpty reports whether no parameters are set.
func (p SoQLParams) IsEmpty() bool {
	return len(p.entries) == 0
}

// Len returns the number of parameters.
func (p SoQLParams) Len() int {
	return len(p.entries)
}

// All iterates over the (key, value) pairs in insertion order.
func (p SoQLParams) All() iter.Seq2[string, string] {
	return func(yield func(string, string) bool) {
		for _, entry := range p.entries {
			if !yield(entry.Name, entry.Value) {
				return
			}
		}
	}
}

func (p SoQLParams) pairs() []Pair {
	return slices.Clone(p.entries)
}
