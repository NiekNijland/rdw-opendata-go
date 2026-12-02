package rdw_test

import (
	"context"
	"errors"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/data"
)

const (
	fBrand            = rdw.RegisteredVehicleFieldBrand
	fCommercialName   = rdw.RegisteredVehicleFieldCommercialName
	fSeatCount        = rdw.RegisteredVehicleFieldSeatCount
	fLicensePlate     = rdw.RegisteredVehicleFieldLicensePlate
	fPrimaryColor     = rdw.RegisteredVehicleFieldPrimaryColor
	fCanBeTransferred = rdw.RegisteredVehicleFieldCanBeTransferred
	fHasOpenRecall    = rdw.RegisteredVehicleFieldHasOpenRecall
	fFirstAdmission   = rdw.RegisteredVehicleFieldFirstAdmissionDate
	fApkExpiry        = rdw.RegisteredVehicleFieldApkExpiryDate
	fRegistration     = rdw.RegisteredVehicleFieldRegistrationDate
)

func emptyBuilder(t *testing.T) vehicleBuilder {
	t.Helper()

	builder, _ := newBuilder(t)

	return builder
}

func invalidMessage(t *testing.T, builder vehicleBuilder) string {
	t.Helper()

	_, err := builder.ToSoQLParams()

	return mustKind(t, err, rdw.KindInvalidQuery).Message
}

func assertWhere(t *testing.T, builder vehicleBuilder, want string) {
	t.Helper()

	assertParam(t, paramsOf(t, builder), "$where", want)
}

func TestTypedWhereTranslatesToRDWFieldKeys(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereEq(fCommercialName, "GSX-R 1100").WhereEq(fCanBeTransferred, true)

	assertWhere(t, query, "(handelsbenaming = 'GSX-R 1100') AND (tenaamstellen_mogelijk = 'Ja')")
}

func TestBoolToJaNeeOnlyKicksInForBooleanTypedFields(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereEq(fSeatCount, true), "aantal_zitplaatsen = true")
}

func TestBoolFalseOnABooleanFieldBecomesNee(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereEq(fHasOpenRecall, false), "openstaande_terugroepactie_indicator = 'Nee'")
}

func TestStringValuesEscapeSingleQuotes(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereEq(fCommercialName, "L'EXCEPTION"), "handelsbenaming = 'L''EXCEPTION'")
}

func TestDatetimeValuesAreISO8601WithMilliseconds(t *testing.T) {
	t.Parallel()

	date := time.Date(1991, 6, 15, 0, 0, 0, 0, time.UTC)
	query := emptyBuilder(t).WhereOp(fFirstAdmission, rdw.OperatorGreaterThanOrEqual, date)

	assertWhere(t, query, "datum_eerste_toelating_dt >= '1991-06-15T00:00:00.000'")
}

func TestDatetimeValuesAreNormalizedToUTCBeforeSerialization(t *testing.T) {
	t.Parallel()

	date, err := time.Parse(time.RFC3339, "2024-07-01T12:00:00+02:00")
	if err != nil {
		t.Fatal(err)
	}

	query := emptyBuilder(t).WhereOp(fFirstAdmission, rdw.OperatorGreaterThanOrEqual, date)

	assertWhere(t, query, "datum_eerste_toelating_dt >= '2024-07-01T10:00:00.000'")
}

func TestWhereInEmitsACommaSeparatedList(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereIn(fLicensePlate, rdw.Values([]string{"AB-12-CD", "XY-34-ZW"})...)

	assertWhere(t, query, "kenteken IN ('AB-12-CD', 'XY-34-ZW')")
}

func TestSelectOrderGroupAndLimitRoundTrip(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).
		Select(fBrand, fCommercialName).
		GroupBy(fBrand).
		OrderBy(fBrand, rdw.Desc).
		Limit(50).
		Offset(100)

	params := paramsOf(t, query)
	assertParam(t, params, "$select", "merk, handelsbenaming")
	assertParam(t, params, "$group", "merk")
	assertParam(t, params, "$order", "merk DESC")
	assertParam(t, params, "$limit", "50")
	assertParam(t, params, "$offset", "100")
}

func TestParamsAreEmittedInAStableOrder(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).
		Offset(1).
		Limit(2).
		OrderBy(fBrand, rdw.Asc).
		HavingRaw("count(*) > 1").
		GroupBy(fBrand).
		WhereEq(fBrand, "AUDI").
		Search("polo").
		Select(fBrand)

	var keys []string
	for key := range paramsOf(t, query).All() {
		keys = append(keys, key)
	}

	want := []string{"$select", "$q", "$where", "$group", "$having", "$order", "$limit", "$offset"}
	if !slices.Equal(keys, want) {
		t.Fatalf("keys = %v, want %v", keys, want)
	}
}

func TestCountAggregateAddsASelectExpression(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).Select(fBrand).CountAll("total").GroupBy(fBrand)

	assertParam(t, paramsOf(t, query), "$select", "merk, count(*) AS total")
}

func TestCountOfAFieldUsesTheRDWKey(t *testing.T) {
	t.Parallel()

	assertParam(t, paramsOf(t, emptyBuilder(t).Count(fBrand, "brands")), "$select", "count(merk) AS brands")
}

func TestSelectIsIdempotentForTheSameField(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).Select(fPrimaryColor).Select(fPrimaryColor).Select(fPrimaryColor, fBrand)

	assertParam(t, paramsOf(t, query), "$select", "eerste_kleur, merk")
}

func TestGroupByIsIdempotentForTheSameField(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).Select(fBrand).GroupBy(fBrand).GroupBy(fBrand)

	assertParam(t, paramsOf(t, query), "$group", "merk")
}

func TestGroupByRawAppendsAnArbitrarySoQLExpression(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).
		SelectRawAs("date_trunc_ym(datum_tenaamstelling_dt)", "bucket").
		GroupBy(fBrand).
		GroupByRaw("date_trunc_ym(datum_tenaamstelling_dt)")

	assertParam(t, paramsOf(t, query), "$group", "merk, date_trunc_ym(datum_tenaamstelling_dt)")
}

func TestGroupByRawIsIdempotentForTheSameExpression(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).
		SelectRawAs("date_trunc_y(datum_tenaamstelling_dt)", "bucket").
		GroupByRaw("date_trunc_y(datum_tenaamstelling_dt)").
		GroupByRaw("date_trunc_y(datum_tenaamstelling_dt)")

	assertParam(t, paramsOf(t, query), "$group", "date_trunc_y(datum_tenaamstelling_dt)")
}

func TestWhereLikeEmitsASQLLikeClauseWithAQuotedPattern(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereLike(fCommercialName, "UP%"), "handelsbenaming LIKE 'UP%'")
}

func TestWhereStartsWithEmitsTheSoQLStartsWithFunction(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereStartsWith(fCommercialName, "UP"), "starts_with(handelsbenaming, 'UP')")
}

func TestWhereContainsEmitsTheSoQLContainsFunction(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereContains(fCommercialName, "GTI"), "contains(handelsbenaming, 'GTI')")
}

func TestTextPredicatesEscapeSingleQuotesInTheValue(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereStartsWith(fCommercialName, "L'EX"), "starts_with(handelsbenaming, 'L''EX')")
}

func TestWhereNotInEmitsANotInClause(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereNotIn(fBrand, "VOLKSWAGEN", "AUDI"), "merk NOT IN ('VOLKSWAGEN', 'AUDI')")
}

func TestWhereNotInRejectsAnEmptyList(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).WhereNotIn(fBrand)), "non-empty value list")
}

func TestWhereInRejectsAnEmptyList(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).WhereIn(fLicensePlate)), "non-empty value list")
}

func TestWhereInPropagatesEncodingErrors(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).WhereIn(fLicensePlate, "ok", math.NaN())), "NAN or INF")
}

func TestWhereNullAndWhereNotNullEmitIsNullClauses(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereNull(fApkExpiry).WhereNotNull(fFirstAdmission)

	assertWhere(t, query, "(vervaldatum_apk_dt IS NULL) AND (datum_eerste_toelating_dt IS NOT NULL)")
}

func TestWhereBetweenEmitsABetweenClauseWithEncodedValues(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereBetween(fSeatCount, 2, 5), "aantal_zitplaatsen BETWEEN 2 AND 5")
}

func TestWhereBetweenEncodesDatesAsDatetimeLiterals(t *testing.T) {
	t.Parallel()

	from := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	to := time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC)
	query := emptyBuilder(t).WhereEq(fBrand, "VOLKSWAGEN").WhereBetween(fFirstAdmission, from, to)

	assertWhere(
		t,
		query,
		"(merk = 'VOLKSWAGEN') AND (datum_eerste_toelating_dt BETWEEN '2020-01-01T00:00:00.000' "+
			"AND '2024-12-31T00:00:00.000')",
	)
}

func TestWhereBetweenPropagatesEncodingErrors(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).WhereBetween(fSeatCount, math.Inf(1), 5)), "NAN or INF")
	assertContains(t, invalidMessage(t, emptyBuilder(t).WhereBetween(fSeatCount, 1, math.NaN())), "NAN or INF")
}

func TestWhereNotBetweenEmitsANotBetweenClause(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereNotBetween(fSeatCount, 2, 5), "aantal_zitplaatsen NOT BETWEEN 2 AND 5")
}

func TestWhereAnyJoinsInnerClausesWithOr(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereEq(fBrand, "VOLKSWAGEN").WhereAny(func(q vehicleBuilder) vehicleBuilder {
		return q.WhereStartsWith(fCommercialName, "GTI").WhereContains(fCommercialName, "R32")
	})

	assertWhere(
		t,
		query,
		"(merk = 'VOLKSWAGEN') AND ((starts_with(handelsbenaming, 'GTI')) OR (contains(handelsbenaming, 'R32')))",
	)
}

func TestWhereAnyWithASingleInnerClauseDoesNotWrapInOrParens(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereAny(func(q vehicleBuilder) vehicleBuilder { return q.WhereEq(fBrand, "AUDI") })

	assertWhere(t, query, "merk = 'AUDI'")
}

func TestWhereAnyRejectsAnEmptyCallback(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereAny(func(q vehicleBuilder) vehicleBuilder { return q })

	assertContains(t, invalidMessage(t, query), "at least one where clause")
}

func TestWhereAnyRejectsACallbackThatReturnsNothing(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereAny(func(vehicleBuilder) vehicleBuilder { return nil })

	assertContains(t, invalidMessage(t, query), "must return a query builder")
}

func TestWhereAnyPropagatesErrorsFromTheCallback(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereAny(func(q vehicleBuilder) vehicleBuilder { return q.Limit(0) })

	assertContains(t, invalidMessage(t, query), "limit must be >= 1")
}

func TestAggregateHelpersAddAliasSelectExpressions(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).
		Sum(fSeatCount, "total_seats").
		Avg(fSeatCount, "avg_seats").
		Min(fSeatCount, "min_seats").
		Max(fSeatCount, "max_seats").
		CountDistinct(fBrand, "brand_variants")

	assertParam(t, paramsOf(t, query), "$select",
		"sum(aantal_zitplaatsen) AS total_seats, avg(aantal_zitplaatsen) AS avg_seats, "+
			"min(aantal_zitplaatsen) AS min_seats, max(aantal_zitplaatsen) AS max_seats, "+
			"count(distinct merk) AS brand_variants")
}

func TestHavingRawEmitsAHavingClause(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).Select(fBrand).CountAll("n").GroupBy(fBrand).HavingRaw("count(*) > 100")

	assertParam(t, paramsOf(t, query), "$having", "count(*) > 100")
}

func TestDistinctPrependsDistinctToTheSelectClause(t *testing.T) {
	t.Parallel()

	assertParam(t, paramsOf(t, emptyBuilder(t).Select(fBrand).Distinct()), "$select", "distinct merk")
}

func TestDistinctWithoutASelectIsAnError(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).Distinct()), "distinct() requires")
}

func TestWhereNotWrapsASubGroupInNot(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereNot(func(q vehicleBuilder) vehicleBuilder {
		return q.WhereEq(fBrand, "VOLKSWAGEN").WhereStartsWith(fCommercialName, "UP")
	})

	assertWhere(t, query, "NOT ((merk = 'VOLKSWAGEN') AND (starts_with(handelsbenaming, 'UP')))")
}

func TestWhereNotWithWhereAnyInsideNegatesAnOrGroup(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereNot(func(q vehicleBuilder) vehicleBuilder {
		return q.WhereAny(func(q vehicleBuilder) vehicleBuilder {
			return q.WhereEq(fBrand, "A").WhereEq(fBrand, "B")
		})
	})

	assertWhere(t, query, "NOT ((merk = 'A') OR (merk = 'B'))")
}

func TestWhereNotRejectsAnEmptyCallback(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).WhereNot(func(q vehicleBuilder) vehicleBuilder { return q })

	assertContains(t, invalidMessage(t, query), "whereNot callback must add at least one where clause")
}

func TestSearchSetsTheFullTextQParameter(t *testing.T) {
	t.Parallel()

	params := paramsOf(t, emptyBuilder(t).WhereEq(fBrand, "VOLKSWAGEN").Search("polo bluemotion"))

	assertParam(t, params, "$q", "polo bluemotion")
	assertParam(t, params, "$where", "merk = 'VOLKSWAGEN'")
}

func TestSearchRejectsAWhitespaceOnlyQuery(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).Search("   ")), "non-empty")
}

func TestExistsReturnsTrueWhenARowIsReturned(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t, jsonResponse(`[{"kenteken": "AB-123-C"}]`))

	found, err := query.Exists(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, found, true)
	assertEqual(t, queryValue(t, spy.last(t), "$limit"), "1")
}

func TestExistsReturnsFalseOnAnEmptyResponse(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, rdw.NewResponse(200, "[]"))

	found, err := query.Exists(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, found, false)
}

func TestExistsReportsErrors(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, rdw.NewResponse(500, ""))

	if _, err := query.Exists(context.Background()); err == nil {
		t.Fatal("Exists swallowed the error")
	}
}

func TestPluckReturnsAListOfCastValuesForOneField(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t, rdw.NewResponse(200, readFixture(t, "seat_counts.json")))

	seats, err := query.Pluck(context.Background(), fSeatCount)
	if err != nil {
		t.Fatal(err)
	}

	want := []data.FieldValue{data.Integer(5), data.Integer(7), data.Null()}
	if !slices.EqualFunc(seats, want, data.FieldValue.Equal) {
		t.Fatalf("seats = %+v, want %+v", seats, want)
	}

	assertEqual(t, queryValue(t, spy.last(t), "$select"), "aantal_zitplaatsen")
}

func TestPluckOfADateFieldReturnsDates(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, jsonResponse(`[{"vervaldatum_apk_dt": "2026-11-03T00:00:00.000"}]`))

	dates, err := query.Pluck(context.Background(), fApkExpiry)
	if err != nil {
		t.Fatal(err)
	}

	want := []data.FieldValue{data.Date(time.Date(2026, 11, 3, 0, 0, 0, 0, time.UTC))}
	if !slices.EqualFunc(dates, want, data.FieldValue.Equal) {
		t.Fatalf("dates = %+v", dates)
	}
}

func TestPluckReportsErrors(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, rdw.NewResponse(500, ""))

	if _, err := query.Pluck(context.Background(), fSeatCount); err == nil {
		t.Fatal("Pluck swallowed the error")
	}
}

func TestRawEscapeHatchesArePassedThroughUnchanged(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).
		WhereRaw("datum_eerste_toelating_dt < '1992-01-01T00:00:00.000'").
		SelectRawAs("count(distinct handelsbenaming)", "variants")

	params := paramsOf(t, query)
	assertParam(t, params, "$where", "datum_eerste_toelating_dt < '1992-01-01T00:00:00.000'")
	assertParam(t, params, "$select", "count(distinct handelsbenaming) AS variants")
}

func TestSelectRawWithoutAnAliasIsAppendedVerbatim(t *testing.T) {
	t.Parallel()

	assertParam(t, paramsOf(t, emptyBuilder(t).SelectRaw("count(*)")), "$select", "count(*)")
}

func TestOrderByRawAppendsVerbatim(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).OrderBy(fBrand, rdw.Asc).OrderByRaw("n DESC")

	assertParam(t, paramsOf(t, query), "$order", "merk ASC, n DESC")
}

func TestBuilderIsImmutableEachCallReturnsANewInstance(t *testing.T) {
	t.Parallel()

	first := emptyBuilder(t)
	second := first.WhereEq(fBrand, "VOLKSWAGEN")

	assertEqual(t, paramsOf(t, first).IsEmpty(), true)

	if _, ok := paramsOf(t, second).Get("$where"); !ok {
		t.Fatal("derived builder lost its where clause")
	}
}

func TestSiblingBuildersDoNotShareClauses(t *testing.T) {
	t.Parallel()

	base := emptyBuilder(t).WhereEq(fBrand, "A")
	left := base.WhereEq(fCommercialName, "L")
	right := base.WhereEq(fCommercialName, "R")

	assertWhere(t, left, "(merk = 'A') AND (handelsbenaming = 'L')")
	assertWhere(t, right, "(merk = 'A') AND (handelsbenaming = 'R')")
	assertWhere(t, base, "merk = 'A'")
}

func TestGetHydratesResponseRowsIntoRecordInstances(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, rdw.NewResponse(200, readFixture(t, "vehicle_page.json")))

	vehicles, err := query.WhereEq(fBrand, "VOLKSWAGEN").Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(vehicles), 1)
	equalPtr(t, vehicles[0].LicensePlate, "AB-123-C")
	equalPtr(t, vehicles[0].SeatCount, 5)
	equalPtr(t, vehicles[0].CanBeTransferred, true)
	assertEqual(t, vehicles[0].RegistrationDate.Format(time.RFC3339), "2022-09-30T00:00:00Z")
}

func TestFirstAppendsALimitOfOne(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t, jsonResponse(`[{"kenteken": "AB-123-C"}]`))

	vehicle, found, err := query.First(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, found, true)
	equalPtr(t, vehicle.LicensePlate, "AB-123-C")
	assertEqual(t, queryValue(t, spy.last(t), "$limit"), "1")
}

func TestFirstReportsNothingOnAnEmptyResponse(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, rdw.NewResponse(200, "[]"))

	_, found, err := query.First(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, found, false)
}

func collectPlates(t *testing.T, builder vehicleBuilder, pageSize uint64) []string {
	t.Helper()

	records, err := rdw.TryCollect(builder.Iterate(context.Background(), pageSize))
	if err != nil {
		t.Fatal(err)
	}

	plates := make([]string, 0, len(records))
	for index := range records {
		plates = append(plates, *records[index].LicensePlate)
	}

	return plates
}

func TestIteratePagesThroughResultsLazily(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(
		t,
		rdw.NewResponse(200, readFixture(t, "plates_page_one.json")),
		rdw.NewResponse(200, readFixture(t, "plates_page_two.json")),
	)

	plates := collectPlates(t, query, 2)

	if !slices.Equal(plates, []string{"AA-1", "AA-2", "AA-3"}) {
		t.Fatalf("plates = %v", plates)
	}

	assertEqual(t, spy.count(), 2)
	assertEqual(t, queryValue(t, spy.at(t, 0), "$limit"), "2")
	assertEqual(t, queryValue(t, spy.at(t, 0), "$offset"), "0")
	assertEqual(t, queryValue(t, spy.at(t, 1), "$limit"), "2")
	assertEqual(t, queryValue(t, spy.at(t, 1), "$offset"), "2")
}

func TestIterateFetchesLazily(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t, rdw.NewResponse(200, readFixture(t, "plates_page_one.json")))

	sequence := query.Iterate(context.Background(), 2)
	assertEqual(t, spy.count(), 0)

	for record, err := range sequence {
		if err != nil {
			t.Fatal(err)
		}

		equalPtr(t, record.LicensePlate, "AA-1")

		break
	}

	assertEqual(t, spy.count(), 1)
}

func TestIterateRespectsAPreSetOuterOffset(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t, jsonResponse(`[{"kenteken": "AA-1"}]`))

	plates := collectPlates(t, query.Offset(50), 10)

	assertEqual(t, len(plates), 1)
	assertEqual(t, queryValue(t, spy.last(t), "$offset"), "50")
	assertEqual(t, queryValue(t, spy.last(t), "$limit"), "10")
}

func TestIterateStopsWhenTheHardLimitIsReached(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t, rdw.NewResponse(200, readFixture(t, "plates_page_one.json")))

	plates := collectPlates(t, query.Limit(2), 10)

	assertEqual(t, len(plates), 2)
	assertEqual(t, spy.count(), 1)
}

func TestIterateShrinksTheLastPageToTheRemainingLimit(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(
		t,
		rdw.NewResponse(200, readFixture(t, "plates_page_one.json")),
		rdw.NewResponse(200, readFixture(t, "plates_page_two.json")),
	)

	plates := collectPlates(t, query.Limit(3), 2)

	assertEqual(t, len(plates), 3)
	assertEqual(t, queryValue(t, spy.at(t, 1), "$limit"), "1")
}

func TestIterateStopsOnAnEmptyPage(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(
		t,
		rdw.NewResponse(200, readFixture(t, "plates_page_one.json")),
		rdw.NewResponse(200, "[]"),
	)

	plates := collectPlates(t, query, 2)

	assertEqual(t, len(plates), 2)
	assertEqual(t, spy.count(), 2)
}

func TestIterateRejectsAZeroPageSize(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t)

	_, err := rdw.TryCollect(query.Iterate(context.Background(), 0))

	assertContains(t, err.Error(), "pageSize must be > 0")
	assertEqual(t, spy.count(), 0)
}

func TestIterateReportsABuilderErrorWithoutARequest(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t)

	_, err := rdw.TryCollect(query.Limit(0).Iterate(context.Background(), 5))

	assertKind(t, err, rdw.KindInvalidQuery)
	assertEqual(t, spy.count(), 0)
}

func TestIterateSurfacesRequestErrorsOnce(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, rdw.NewResponse(500, "boom"))

	yields := 0

	for _, err := range query.Iterate(context.Background(), 10) {
		yields++

		assertKind(t, err, rdw.KindHTTP)
	}

	assertEqual(t, yields, 1)
}

func TestOperatorParsingRejectsUnknownOperators(t *testing.T) {
	t.Parallel()

	_, err := rdw.ParseOperator("); DROP")

	assertContains(t, err.Error(), `Operator "); DROP" is not allowed`)

	for _, allowed := range []string{"=", "!=", "<>", "<", "<=", ">", ">=", "LIKE", "NOT LIKE"} {
		operator, err := rdw.ParseOperator(allowed)
		if err != nil {
			t.Fatal(err)
		}

		assertEqual(t, operator.String(), allowed)
	}

	assertEqual(t, rdw.Operator(0).String(), "")
}

func TestWhereOpEmitsTheOperator(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereOp(fSeatCount, rdw.OperatorLessThan, 4), "aantal_zitplaatsen < 4")
}

func TestWhereRejectsNonFiniteFloats(t *testing.T) {
	t.Parallel()

	for _, value := range []float64{math.Inf(1), math.Inf(-1), math.NaN()} {
		query := emptyBuilder(t).WhereEq(rdw.RegisteredVehicleFieldLength, value)

		assertContains(t, invalidMessage(t, query), "NAN or INF")
	}
}

func TestWhereAcceptsFiniteFloats(t *testing.T) {
	t.Parallel()

	assertWhere(t, emptyBuilder(t).WhereEq(rdw.RegisteredVehicleFieldLength, 4.5), "lengte = 4.5")
	assertWhere(t, emptyBuilder(t).WhereEq(rdw.RegisteredVehicleFieldLength, float32(0.5)), "lengte = 0.5")
	assertWhere(t, emptyBuilder(t).WhereEq(rdw.RegisteredVehicleFieldLength, 1e21), "lengte = 1000000000000000000000")
}

func TestWhereAcceptsEveryIntegerKind(t *testing.T) {
	t.Parallel()

	values := []any{
		int(7), int8(7), int16(7), int32(7), int64(7), uint(7), uint8(7), uint16(7), uint32(7), uint64(7),
	}

	for _, value := range values {
		assertWhere(t, emptyBuilder(t).WhereEq(fSeatCount, value), "aantal_zitplaatsen = 7")
	}

	assertWhere(
		t,
		emptyBuilder(t).WhereEq(fSeatCount, uint64(math.MaxUint64)),
		"aantal_zitplaatsen = 18446744073709551615",
	)
}

func TestWhereRejectsUnsupportedValueTypes(t *testing.T) {
	t.Parallel()

	for _, value := range []any{nil, []string{"a"}, struct{}{}} {
		assertContains(t, invalidMessage(t, emptyBuilder(t).WhereEq(fBrand, value)), "does not accept values of type")
	}
}

func TestSelectRawAliasMustBeASimpleIdentifier(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).SelectRawAs("count(*)", "weird alias-with-stuff")

	assertContains(t, invalidMessage(t, query), `Alias "weird alias-with-stuff" must match`)
}

func TestSelectRawAcceptsAWellFormedAlias(t *testing.T) {
	t.Parallel()

	assertParam(t, paramsOf(t, emptyBuilder(t).SelectRawAs("count(*)", "total_count")), "$select", "count(*) AS total_count")
	assertParam(t, paramsOf(t, emptyBuilder(t).SelectRawAs("count(*)", "_n1")), "$select", "count(*) AS _n1")
}

func TestSelectRawAliasCannotStartWithADigit(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).SelectRawAs("count(*)", "1n")), "must match")
	assertContains(t, invalidMessage(t, emptyBuilder(t).SelectRawAs("count(*)", "")), "must match")
}

func TestLimitMustBeAtLeastOne(t *testing.T) {
	t.Parallel()

	assertContains(t, invalidMessage(t, emptyBuilder(t).Limit(0)), "limit must be >= 1")
}

func TestTheFirstErrorWinsAndLaterCallsDoNotHideIt(t *testing.T) {
	t.Parallel()

	query := emptyBuilder(t).Limit(0).Search("   ").WhereEq(fBrand, "AUDI")

	assertContains(t, invalidMessage(t, query), "limit must be >= 1")
}

func TestExecutionMethodsReportADeferredErrorWithoutARequest(t *testing.T) {
	t.Parallel()

	query, spy := newBuilder(t)
	ctx := context.Background()

	_, err := query.Limit(0).Get(ctx)
	assertKind(t, err, rdw.KindInvalidQuery)

	_, err = query.Limit(0).GetProjection(ctx)
	assertKind(t, err, rdw.KindInvalidQuery)

	_, _, err = query.Limit(0).First(ctx)
	assertKind(t, err, rdw.KindInvalidQuery)

	assertEqual(t, spy.count(), 0)

	if !errors.Is(err, rdw.ErrInvalidQuery) {
		t.Fatal("error does not match ErrInvalidQuery")
	}
}

func TestGetProjectionReturnsRawRows(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t, jsonResponse(`[{"merk": "VOLKSWAGEN", "count": "3"}]`))

	rows, err := query.Select(fBrand).CountAll("count").GroupBy(fBrand).GetProjection(context.Background())
	if err != nil {
		t.Fatal(err)
	}

	assertEqual(t, len(rows), 1)
	assertEqual(t, rows[0]["merk"], any("VOLKSWAGEN"))
	assertEqual(t, rows[0]["count"], any("3"))
}

func TestFieldsFromOtherDatasetsHaveTheirOwnTypes(t *testing.T) {
	t.Parallel()

	client, _ := newClient(t)
	query := client.RegisteredVehicleFuels().WhereEq(rdw.RegisteredVehicleFuelFieldFuelDescription, "Benzine")

	assertParam(t, paramsOf(t, query), "$where", "brandstof_omschrijving = 'Benzine'")
}

func TestGetPropagatesTransportFailures(t *testing.T) {
	t.Parallel()

	query, _ := newBuilder(t)

	_, err := query.Get(context.Background())

	assertKind(t, err, rdw.KindTransport)
	assertEqual(t, strings.HasPrefix(err.Error(), "RDW request failed"), true)
}
