// Package data holds raw Socrata rows and the pure functions that cast single
// raw RDW values into their public form.
//
// Dates are parsed with exact formats and normalized to midnight UTC.
// Decimals stay as strings to avoid silent precision loss. Booleans accept the
// canonical Ja/Nee pair RDW uses for binary indicators; anything else becomes
// nil so unexpected vocabularies surface as "unknown" rather than being
// coerced to false.
package data
