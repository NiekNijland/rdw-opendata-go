package data

// Row is a raw Socrata row: field key to decoded JSON value.
//
// Numbers are json.Number when a row comes from the client, so no precision is
// lost before a value is cast. Plain Go numbers are accepted as well.
type Row map[string]any
