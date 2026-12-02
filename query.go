package rdw

import (
	"context"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"

	"github.com/NiekNijland/rdw-opendata-go/data"
)

// Field is a generated field type for one dataset, such as RegisteredVehicleField.
//
// Query builder methods take values of this type instead of Dutch strings.
type Field interface {
	// RDWKey is the RDW field key sent to Socrata, for example handelsbenaming.
	RDWKey() string
	// Name is the variant name, for example CommercialName.
	Name() string
	// CastType is how values of this field are cast during hydration.
	CastType() data.CastType
}

// QueryBuilder is a fluent SoQL builder bound to a single dataset and generic
// over its record type R and field type F.
//
// Typed methods accept values of the dataset's generated field type (F) and
// translate them to RDW field keys at request time, so a field of another
// dataset does not compile. Raw escape hatches (WhereRaw, SelectRaw,
// GroupByRaw, OrderByRaw, HavingRaw) take SoQL expressions verbatim and must
// use RDW field keys, not English names.
//
// The builder is immutable: every method returns a modified copy, so a
// partially built query can be shared and reused.
//
// Invalid arguments (an empty WhereIn list, a bad alias, a zero limit) do not
// panic and do not break the chain. The first error is remembered and
// reported by ToSoQLParams and by every method that executes the query.
type QueryBuilder[R any, F Field] struct {
	client    *SocrataClient
	hydrate   func(Row) R
	err       error
	having    string
	search    string
	wheres    []string
	selects   []string
	groups    []string
	orders    []string
	limit     uint64
	offset    uint64
	dataset   DatasetID
	hasLimit  bool
	hasOffset bool
	hasHaving bool
	hasSearch bool
	distinct  bool
}

func newQueryBuilder[R any, F Field](
	client *SocrataClient,
	dataset DatasetID,
	hydrate func(Row) R,
) *QueryBuilder[R, F] {
	return &QueryBuilder[R, F]{client: client, dataset: dataset, hydrate: hydrate}
}

func (b *QueryBuilder[R, F]) fresh() *QueryBuilder[R, F] {
	return newQueryBuilder[R, F](b.client, b.dataset, b.hydrate)
}

func (b *QueryBuilder[R, F]) clone() *QueryBuilder[R, F] {
	next := *b
	next.wheres = slices.Clone(b.wheres)
	next.selects = slices.Clone(b.selects)
	next.groups = slices.Clone(b.groups)
	next.orders = slices.Clone(b.orders)

	return &next
}

func (b *QueryBuilder[R, F]) chain(apply func(*QueryBuilder[R, F]) error) *QueryBuilder[R, F] {
	next := b.clone()
	if next.err != nil {
		return next
	}

	if err := apply(next); err != nil {
		next.err = err
	}

	return next
}

func pushUnique(list []string, key string) []string {
	if slices.Contains(list, key) {
		return list
	}

	return append(list, key)
}

func isValidAlias(alias string) bool {
	if alias == "" {
		return false
	}

	for index := range len(alias) {
		character := alias[index]
		letter := character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character == '_'

		if letter || index > 0 && character >= '0' && character <= '9' {
			continue
		}

		return false
	}

	return true
}

func joinGroup(clauses []string, glue string) string {
	if len(clauses) == 1 {
		return clauses[0]
	}

	return "(" + strings.Join(clauses, ") "+glue+" (") + ")"
}

// WhereEq adds field = value.
//
// Value is a string, bool, integer, float or time.Time. Booleans on Ja/Nee
// fields are translated, times are serialized as Socrata datetime literals in
// UTC. Use WhereNull for null comparisons.
func (b *QueryBuilder[R, F]) WhereEq(field F, value any) *QueryBuilder[R, F] {
	return b.WhereOp(field, OperatorEqual, value)
}

// WhereOp adds field <operator> value.
func (b *QueryBuilder[R, F]) WhereOp(field F, operator Operator, value any) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		encoded, err := encodeValue(field.CastType(), value)
		if err != nil {
			return err
		}

		next.wheres = append(next.wheres, field.RDWKey()+" "+operator.String()+" "+encoded)

		return nil
	})
}

func (b *QueryBuilder[R, F]) whereList(field F, values []any, keyword, name string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		if len(values) == 0 {
			return newInvalidQueryError(name + " requires a non-empty value list.")
		}

		encoded := make([]string, 0, len(values))

		for _, value := range values {
			text, err := encodeValue(field.CastType(), value)
			if err != nil {
				return err
			}

			encoded = append(encoded, text)
		}

		next.wheres = append(next.wheres, field.RDWKey()+" "+keyword+" ("+strings.Join(encoded, ", ")+")")

		return nil
	})
}

// WhereIn adds field IN (...). It rejects an empty list.
func (b *QueryBuilder[R, F]) WhereIn(field F, values ...any) *QueryBuilder[R, F] {
	return b.whereList(field, values, "IN", "whereIn")
}

// WhereNotIn adds field NOT IN (...). It rejects an empty list.
func (b *QueryBuilder[R, F]) WhereNotIn(field F, values ...any) *QueryBuilder[R, F] {
	return b.whereList(field, values, "NOT IN", "whereNotIn")
}

// WhereRaw adds a raw SoQL predicate. Use RDW field keys, not English names.
func (b *QueryBuilder[R, F]) WhereRaw(expression string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.wheres = append(next.wheres, expression)

		return nil
	})
}

// WhereLike adds a SQL style LIKE with explicit % wildcards. It is case-sensitive.
func (b *QueryBuilder[R, F]) WhereLike(field F, pattern string) *QueryBuilder[R, F] {
	return b.WhereRaw(field.RDWKey() + " LIKE " + quoteString(pattern))
}

// WhereStartsWith adds the SoQL starts_with() prefix predicate. It is case-sensitive.
func (b *QueryBuilder[R, F]) WhereStartsWith(field F, prefix string) *QueryBuilder[R, F] {
	return b.WhereRaw("starts_with(" + field.RDWKey() + ", " + quoteString(prefix) + ")")
}

// WhereContains adds the SoQL contains() substring predicate. It is case-insensitive per Socrata.
func (b *QueryBuilder[R, F]) WhereContains(field F, substring string) *QueryBuilder[R, F] {
	return b.WhereRaw("contains(" + field.RDWKey() + ", " + quoteString(substring) + ")")
}

// WhereNull adds field IS NULL.
func (b *QueryBuilder[R, F]) WhereNull(field F) *QueryBuilder[R, F] {
	return b.WhereRaw(field.RDWKey() + " IS NULL")
}

// WhereNotNull adds field IS NOT NULL.
func (b *QueryBuilder[R, F]) WhereNotNull(field F) *QueryBuilder[R, F] {
	return b.WhereRaw(field.RDWKey() + " IS NOT NULL")
}

func (b *QueryBuilder[R, F]) whereRange(field F, minimum, maximum any, keyword string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		low, err := encodeValue(field.CastType(), minimum)
		if err != nil {
			return err
		}

		high, err := encodeValue(field.CastType(), maximum)
		if err != nil {
			return err
		}

		next.wheres = append(next.wheres, field.RDWKey()+" "+keyword+" "+low+" AND "+high)

		return nil
	})
}

// WhereBetween adds field BETWEEN minimum AND maximum.
func (b *QueryBuilder[R, F]) WhereBetween(field F, minimum, maximum any) *QueryBuilder[R, F] {
	return b.whereRange(field, minimum, maximum, "BETWEEN")
}

// WhereNotBetween adds field NOT BETWEEN minimum AND maximum.
func (b *QueryBuilder[R, F]) WhereNotBetween(field F, minimum, maximum any) *QueryBuilder[R, F] {
	return b.whereRange(field, minimum, maximum, "NOT BETWEEN")
}

func (b *QueryBuilder[R, F]) subClauses(
	callback func(*QueryBuilder[R, F]) *QueryBuilder[R, F],
	name string,
) ([]string, error) {
	result := callback(b.fresh())
	if result == nil {
		return nil, newInvalidQueryError(name + " callback must return a query builder.")
	}

	if result.err != nil {
		return nil, result.err
	}

	if len(result.wheres) == 0 {
		return nil, newInvalidQueryError(name + " callback must add at least one where clause.")
	}

	return result.wheres, nil
}

// WhereAny adds an OR-group of where clauses.
//
// The callback receives a fresh builder bound to the same dataset. Its chained
// clauses are combined with OR instead of the default AND.
func (b *QueryBuilder[R, F]) WhereAny(callback func(*QueryBuilder[R, F]) *QueryBuilder[R, F]) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		clauses, err := b.subClauses(callback, "whereAny")
		if err != nil {
			return err
		}

		next.wheres = append(next.wheres, joinGroup(clauses, "OR"))

		return nil
	})
}

// WhereNot NOT-wraps a group of where clauses. The callback's clauses are
// AND-joined inside the NOT; combine with WhereAny inside for NOT (a OR b).
func (b *QueryBuilder[R, F]) WhereNot(callback func(*QueryBuilder[R, F]) *QueryBuilder[R, F]) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		clauses, err := b.subClauses(callback, "whereNot")
		if err != nil {
			return err
		}

		next.wheres = append(next.wheres, "NOT ("+joinGroup(clauses, "AND")+")")

		return nil
	})
}

// Search sets the Socrata full-text search across all string columns ($q).
//
// The query is tokenized by whitespace and rows must contain every token.
func (b *QueryBuilder[R, F]) Search(query string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		if strings.TrimSpace(query) == "" {
			return newInvalidQueryError("search() requires a non-empty query.")
		}

		next.search = query
		next.hasSearch = true

		return nil
	})
}

// Select selects fields. Repeating a field is idempotent, because RDW rejects
// a duplicated $select column with HTTP 400.
func (b *QueryBuilder[R, F]) Select(fields ...F) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		for _, field := range fields {
			next.selects = pushUnique(next.selects, field.RDWKey())
		}

		return nil
	})
}

// SelectRaw appends an arbitrary SoQL projection.
func (b *QueryBuilder[R, F]) SelectRaw(expression string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.selects = append(next.selects, expression)

		return nil
	})
}

// SelectRawAs appends an arbitrary SoQL projection under an alias.
//
// Aliases must match [A-Za-z_][A-Za-z0-9_]*.
func (b *QueryBuilder[R, F]) SelectRawAs(expression, alias string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		if !isValidAlias(alias) {
			return newInvalidQueryError(fmt.Sprintf(
				"Alias %q must match /^[A-Za-z_][A-Za-z0-9_]*$/ (letters, digits, underscore; not starting with a digit).",
				alias,
			))
		}

		next.selects = append(next.selects, expression+" AS "+alias)

		return nil
	})
}

// Distinct marks the projection as DISTINCT. It requires at least one Select
// or SelectRaw call before the query is executed.
func (b *QueryBuilder[R, F]) Distinct() *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.distinct = true

		return nil
	})
}

// GroupBy groups by fields. It is idempotent for the same field.
func (b *QueryBuilder[R, F]) GroupBy(fields ...F) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		for _, field := range fields {
			next.groups = pushUnique(next.groups, field.RDWKey())
		}

		return nil
	})
}

// GroupByRaw groups by an arbitrary SoQL expression such as
// date_trunc_ym(datum_eerste_toelating_dt). It is idempotent for
// string-equal expressions.
func (b *QueryBuilder[R, F]) GroupByRaw(expression string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.groups = pushUnique(next.groups, expression)

		return nil
	})
}

// OrderBy orders by a field.
func (b *QueryBuilder[R, F]) OrderBy(field F, direction SortDirection) *QueryBuilder[R, F] {
	return b.OrderByRaw(field.RDWKey() + " " + direction.String())
}

// OrderByRaw orders by an arbitrary SoQL expression such as "count DESC".
func (b *QueryBuilder[R, F]) OrderByRaw(expression string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.orders = append(next.orders, expression)

		return nil
	})
}

// Limit sets $limit. It must be at least 1.
func (b *QueryBuilder[R, F]) Limit(limit uint64) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		if limit < 1 {
			return newInvalidQueryError("limit must be >= 1.")
		}

		next.limit = limit
		next.hasLimit = true

		return nil
	})
}

// Offset sets $offset.
func (b *QueryBuilder[R, F]) Offset(offset uint64) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.offset = offset
		next.hasOffset = true

		return nil
	})
}

// CountAll adds count(*) to the projection under alias.
func (b *QueryBuilder[R, F]) CountAll(alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("count(*)", alias)
}

// Count adds count(field) to the projection under alias.
func (b *QueryBuilder[R, F]) Count(field F, alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("count("+field.RDWKey()+")", alias)
}

// CountDistinct adds count(distinct field) to the projection under alias.
func (b *QueryBuilder[R, F]) CountDistinct(field F, alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("count(distinct "+field.RDWKey()+")", alias)
}

// Sum adds sum(field) to the projection under alias.
func (b *QueryBuilder[R, F]) Sum(field F, alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("sum("+field.RDWKey()+")", alias)
}

// Avg adds avg(field) to the projection under alias.
func (b *QueryBuilder[R, F]) Avg(field F, alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("avg("+field.RDWKey()+")", alias)
}

// Min adds min(field) to the projection under alias.
func (b *QueryBuilder[R, F]) Min(field F, alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("min("+field.RDWKey()+")", alias)
}

// Max adds max(field) to the projection under alias.
func (b *QueryBuilder[R, F]) Max(field F, alias string) *QueryBuilder[R, F] {
	return b.SelectRawAs("max("+field.RDWKey()+")", alias)
}

// HavingRaw sets $having. Reference aggregate columns and the aliases you
// passed to Sum, Avg and friends, for example "count(*) > 100".
func (b *QueryBuilder[R, F]) HavingRaw(expression string) *QueryBuilder[R, F] {
	return b.chain(func(next *QueryBuilder[R, F]) error {
		next.having = expression
		next.hasHaving = true

		return nil
	})
}

// ToSoQLParams returns the query parameters ($select, $where and so on) exactly
// as they will be sent, without performing the request.
//
// It returns an error matching ErrInvalidQuery when an earlier builder call
// received an argument it cannot encode, or when Distinct is used without a
// select.
func (b *QueryBuilder[R, F]) ToSoQLParams() (SoQLParams, error) {
	if b.err != nil {
		return SoQLParams{}, b.err
	}

	if b.distinct && len(b.selects) == 0 {
		return SoQLParams{}, newInvalidQueryError(
			"distinct() requires at least one select() or select_raw() call before the query is executed.",
		)
	}

	var params SoQLParams

	if len(b.selects) > 0 {
		params = params.Insert("$select", b.selectClause())
	}

	if b.hasSearch {
		params = params.Insert("$q", b.search)
	}

	if len(b.wheres) > 0 {
		params = params.Insert("$where", joinGroup(b.wheres, "AND"))
	}

	if len(b.groups) > 0 {
		params = params.Insert("$group", strings.Join(b.groups, ", "))
	}

	if b.hasHaving {
		params = params.Insert("$having", b.having)
	}

	if len(b.orders) > 0 {
		params = params.Insert("$order", strings.Join(b.orders, ", "))
	}

	if b.hasLimit {
		params = params.Insert("$limit", strconv.FormatUint(b.limit, 10))
	}

	if b.hasOffset {
		params = params.Insert("$offset", strconv.FormatUint(b.offset, 10))
	}

	return params, nil
}

func (b *QueryBuilder[R, F]) selectClause() string {
	selected := strings.Join(b.selects, ", ")
	if b.distinct {
		return "distinct " + selected
	}

	return selected
}

func (b *QueryBuilder[R, F]) fetchRows(ctx context.Context, params SoQLParams) ([]Row, error) {
	return b.client.GetRows(ctx, b.dataset.String(), params)
}

// Get fetches one page of hydrated records.
func (b *QueryBuilder[R, F]) Get(ctx context.Context) ([]R, error) {
	params, err := b.ToSoQLParams()
	if err != nil {
		return nil, err
	}

	rows, err := b.fetchRows(ctx, params)
	if err != nil {
		return nil, err
	}

	records := make([]R, 0, len(rows))
	for _, row := range rows {
		records = append(records, b.hydrate(row))
	}

	return records, nil
}

// First fetches the first matching record and reports whether there was one.
// It adds $limit=1.
//
//nolint:gocritic // unnamedResult conflicts with nonamedreturns, and an Option return would hide the error
func (b *QueryBuilder[R, F]) First(ctx context.Context) (R, bool, error) {
	records, err := b.Limit(1).Get(ctx)
	if err != nil || len(records) == 0 {
		var none R

		return none, false, err
	}

	return records[0], true, nil
}

// Exists reports whether at least one row matches. It issues a single-row
// request and skips hydration.
func (b *QueryBuilder[R, F]) Exists(ctx context.Context) (bool, error) {
	rows, err := b.Limit(1).GetProjection(ctx)
	if err != nil {
		return false, err
	}

	return len(rows) > 0, nil
}

// Pluck returns one column's values, cast through the same rules the records use.
//
// It is cheaper than hydrating full records for "every license plate" style queries.
func (b *QueryBuilder[R, F]) Pluck(ctx context.Context, field F) ([]data.FieldValue, error) {
	rows, err := b.Select(field).GetProjection(ctx)
	if err != nil {
		return nil, err
	}

	values := make([]data.FieldValue, 0, len(rows))
	for _, row := range rows {
		values = append(values, data.Cast(field.CastType(), row[field.RDWKey()]))
	}

	return values, nil
}

// GetProjection returns raw rows without hydration, for aggregates, grouped
// queries and arbitrary SelectRaw projections where the record schema does not
// apply.
func (b *QueryBuilder[R, F]) GetProjection(ctx context.Context) ([]Row, error) {
	params, err := b.ToSoQLParams()
	if err != nil {
		return nil, err
	}

	return b.fetchRows(ctx, params)
}

// Iterate pages through the full result set lazily.
//
// An outer Limit or Offset on the builder is respected as the bounds of the
// window, while each request pulls pageSize rows from RDW. A failing request
// yields one error and ends the sequence. A pageSize of 0 yields an error
// without making a request.
func (b *QueryBuilder[R, F]) Iterate(ctx context.Context, pageSize uint64) iter.Seq2[R, error] {
	return func(yield func(R, error) bool) {
		var none R

		if pageSize == 0 {
			yield(none, newInvalidQueryError("pageSize must be > 0."))

			return
		}

		base, err := b.ToSoQLParams()
		if err != nil {
			yield(none, err)

			return
		}

		base = base.Remove("$limit").Remove("$offset")

		b.paginate(ctx, base, pageSize, yield)
	}
}

func (b *QueryBuilder[R, F]) paginate(
	ctx context.Context,
	base SoQLParams,
	pageSize uint64,
	yield func(R, error) bool,
) {
	var (
		none    R
		emitted uint64
	)

	for {
		requestSize := pageSize

		if b.hasLimit {
			remaining := b.limit - min(emitted, b.limit)
			if remaining == 0 {
				return
			}

			requestSize = min(remaining, pageSize)
		}

		params := base.
			Insert("$limit", strconv.FormatUint(requestSize, 10)).
			Insert("$offset", strconv.FormatUint(b.offset+emitted, 10))

		rows, err := b.fetchRows(ctx, params)
		if err != nil {
			yield(none, err)

			return
		}

		if len(rows) == 0 {
			return
		}

		emitted += uint64(len(rows))

		for _, row := range rows {
			if !yield(b.hydrate(row), nil) {
				return
			}
		}

		if uint64(len(rows)) < requestSize {
			return
		}
	}
}

// TryCollect drains a sequence into a slice, stopping at the first error.
func TryCollect[T any](seq iter.Seq2[T, error]) ([]T, error) {
	var items []T

	for item, err := range seq {
		if err != nil {
			return nil, err
		}

		items = append(items, item)
	}

	return items, nil
}
