package rdw_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
	"github.com/NiekNijland/rdw-opendata-go/rdwtest"
)

var errBoom = errors.New("boom")

func emptyResponse() *rdw.Response {
	return rdw.NewResponse(200, "[]")
}

func buildResilient(
	t *testing.T,
	results []result,
	options ...rdw.Option,
) (*rdw.SocrataClient, *spyTransport, *rdwtest.FakeClock) {
	t.Helper()

	spy := newSpyResults(results...)
	clock := rdwtest.NewFakeClock()

	return newSocrata(t, spy, append([]rdw.Option{rdw.WithClock(clock)}, options...)...), spy, clock
}

func responses(
	t *testing.T,
	list []*rdw.Response,
	options ...rdw.Option,
) (*rdw.SocrataClient, *spyTransport, *rdwtest.FakeClock) {
	t.Helper()

	results := make([]result, 0, len(list))
	for _, response := range list {
		results = append(results, result{response: response})
	}

	return buildResilient(t, results, options...)
}

func fetch(client *rdw.SocrataClient) (int, error) {
	rows, err := client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})

	return len(rows), err
}

func mustFetch(t *testing.T, client *rdw.SocrataClient) int {
	t.Helper()

	count, err := fetch(client)
	if err != nil {
		t.Fatalf("fetch: %v", err)
	}

	return count
}

func failedFetch(t *testing.T, client *rdw.SocrataClient) *rdw.Error {
	t.Helper()

	_, err := fetch(client)
	if err == nil {
		t.Fatal("fetch succeeded, want an error")
	}

	var rdwErr *rdw.Error
	if !errors.As(err, &rdwErr) {
		t.Fatalf("error %v is not an *rdw.Error", err)
	}

	return rdwErr
}

func millis(values ...int) []time.Duration {
	durations := make([]time.Duration, 0, len(values))
	for _, value := range values {
		durations = append(durations, time.Duration(value)*time.Millisecond)
	}

	return durations
}

func assertSleeps(t *testing.T, clock *rdwtest.FakeClock, want []time.Duration) {
	t.Helper()

	got := clock.SleepCalls()
	if !slices.Equal(got, want) {
		t.Fatalf("sleeps = %v, want %v", got, want)
	}
}

func TestDefaultsMakeASingleAttempt(t *testing.T) {
	t.Parallel()

	client, spy, clock := responses(t, []*rdw.Response{rdw.NewResponse(500, "boom"), emptyResponse()})

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindHTTP)
	assertEqual(t, err.Code, 500)
	assertEqual(t, err.Body, "boom")
	assertEqual(t, spy.count(), 1)
	assertSleeps(t, clock, []time.Duration{})
}

func TestRetriesOn5xxThenSucceeds(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(503, ""), rdw.NewResponse(500, ""), emptyResponse()},
		rdw.WithMaxRetries(2),
	)

	assertEqual(t, mustFetch(t, client), 0)

	stats := client.Stats()
	assertEqual(t, stats.Requests, uint64(3))
	assertEqual(t, stats.Retries, uint64(2))
	assertEqual(t, stats.Successes, uint64(1))
}

func TestRetries429FirstAndSucceeds(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(429, ""), emptyResponse()},
		rdw.WithMaxRetries(1),
	)

	assertEqual(t, mustFetch(t, client), 0)
	assertEqual(t, client.Stats().Retries, uint64(1))
}

func TestRateLimitErrorOnlyWhenRetriesAreExhausted(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(429, "a").WithHeader("Retry-After", "5"),
			rdw.NewResponse(429, "b").WithHeader("Retry-After", "9"),
		},
		rdw.WithMaxRetries(1),
	)

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindRateLimit)
	assertEqual(t, err.RetryAfter, 9*time.Second)
	assertEqual(t, err.Body, "b")
	assertEqual(t, spy.count(), 2)
	assertEqual(t, client.Stats().ContentFailures, uint64(1))
}

func TestRetriesOnTransportErrors(t *testing.T) {
	t.Parallel()

	client, _, _ := buildResilient(
		t,
		[]result{{err: rdw.NewTransportError(errBoom)}, {response: emptyResponse()}},
		rdw.WithMaxRetries(1),
	)

	assertEqual(t, mustFetch(t, client), 0)
	assertEqual(t, client.Stats().Retries, uint64(1))
}

func TestPlainTransportErrorsAreWrappedAndRetried(t *testing.T) {
	t.Parallel()

	client, _, _ := buildResilient(
		t,
		[]result{{err: errBoom}, {err: errBoom}},
		rdw.WithMaxRetries(1),
	)

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindTransport)
	assertEqual(t, err.Message, "RDW request failed: boom")

	if !errors.Is(err, errBoom) {
		t.Fatal("transport error does not wrap its cause")
	}
}

func TestTransportErrorAfterRetriesIsReportedWithStatusZero(t *testing.T) {
	t.Parallel()

	client, _, _ := buildResilient(t, []result{{err: rdw.NewTransportError(errBoom)}})

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindTransport)
	assertEqual(t, err.Code, 0)
	assertEqual(t, client.Stats().Failures, uint64(1))
}

func TestNonTransportErrorsFromTheTransportAreNotRetried(t *testing.T) {
	t.Parallel()

	client, spy, _ := buildResilient(
		t,
		[]result{{err: rdw.NewHTTPError(500, "faked")}, {response: emptyResponse()}},
		rdw.WithMaxRetries(3),
	)

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindHTTP)
	assertEqual(t, spy.count(), 1)
	assertEqual(t, client.Stats().Failures, uint64(1))
}

func TestBackoffDoublesWithJitterBounds(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(500, ""), rdw.NewResponse(500, ""), rdw.NewResponse(500, ""), emptyResponse(),
		},
		rdw.WithMaxRetries(3),
		rdw.WithRetryDelay(time.Second),
	)

	mustFetch(t, client)

	sleeps := clock.SleepCalls()
	assertEqual(t, len(sleeps), 3)

	var total time.Duration

	for index, base := range []time.Duration{time.Second, 2 * time.Second, 4 * time.Second} {
		if sleeps[index] < base*3/4 || sleeps[index] > base*5/4 {
			t.Fatalf("sleep %v for base %v", sleeps[index], base)
		}

		total += sleeps[index]
	}

	assertEqual(t, client.Stats().TotalSleep, total)
}

type fixedRand struct{ value int64 }

func (f fixedRand) Int64N(n int64) int64 {
	return min(f.value, n-1)
}

func TestInjectedRandomnessMakesTheBackoffDeterministic(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(500, ""), rdw.NewResponse(500, ""), emptyResponse()},
		rdw.WithMaxRetries(2),
		rdw.WithRetryDelay(time.Second),
		rdw.WithRand(fixedRand{value: 0}),
	)

	mustFetch(t, client)

	assertSleeps(t, clock, []time.Duration{750 * time.Millisecond, 1500 * time.Millisecond})
}

func TestHugeBackoffDoesNotOverflow(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(500, ""), emptyResponse()},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(time.Duration(1<<62)),
		rdw.WithRand(fixedRand{value: 0}),
	)

	mustFetch(t, client)

	if sleeps := clock.SleepCalls(); len(sleeps) != 1 || sleeps[0] <= 0 {
		t.Fatalf("sleeps = %v", sleeps)
	}
}

func TestZeroRetryDelaySkipsTheBackoff(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(500, ""), emptyResponse()},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(0),
	)

	mustFetch(t, client)

	assertSleeps(t, clock, []time.Duration{})
}

func TestRetryAfterLargerThanBackoffIsHonouredAndCapped(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(429, "").WithHeader("Retry-After", "10"),
			rdw.NewResponse(503, "").WithHeader("Retry-After", "600"),
			emptyResponse(),
		},
		rdw.WithMaxRetries(2),
		rdw.WithRetryDelay(100*time.Millisecond),
	)

	mustFetch(t, client)

	assertSleeps(t, clock, millis(10_000, 60_000))
}

func TestRetryAfterSmallerThanBackoffIsIgnored(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(429, "").WithHeader("Retry-After", "1"), emptyResponse()},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(10*time.Second),
	)

	mustFetch(t, client)

	if sleep := clock.SleepCalls()[0]; sleep < 7500*time.Millisecond {
		t.Fatalf("sleep = %v", sleep)
	}
}

func TestRetryAfterHTTPDateIsResolvedAgainstTheClock(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(429, "").WithHeader("Retry-After", "Tue, 14 Nov 2023 22:14:00 GMT"),
			emptyResponse(),
		},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(100*time.Millisecond),
	)
	clock.SetNow(time.Unix(1_700_000_010, 0))

	mustFetch(t, client)

	assertSleeps(t, clock, millis(30_000))
}

func TestRetryAfterHTTPDateInThePastMeansNoExtraWait(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(503, "").WithHeader("Retry-After", "Tue, 14 Nov 2023 22:14:00 GMT"),
			emptyResponse(),
		},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(0),
	)
	clock.SetNow(time.Unix(1_800_000_000, 0))

	mustFetch(t, client)

	assertSleeps(t, clock, []time.Duration{})
}

func TestRetryAfterNumericOffsetDatesAreAccepted(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(429, "").WithHeader("Retry-After", "Tue, 14 Nov 2023 22:14:00 +0000"),
			emptyResponse(),
		},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(0),
	)
	clock.SetNow(time.Unix(1_700_000_010, 0))

	mustFetch(t, client)

	assertSleeps(t, clock, millis(30_000))
}

func TestRetryAfterIsIgnoredFor500(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{rdw.NewResponse(500, "").WithHeader("Retry-After", "30"), emptyResponse()},
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(100*time.Millisecond),
	)

	mustFetch(t, client)

	if sleep := clock.SleepCalls()[0]; sleep >= time.Second {
		t.Fatalf("sleep = %v", sleep)
	}
}

func TestRequestDelayAndJitterSkipTheFirstOperation(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{emptyResponse(), emptyResponse(), emptyResponse()},
		rdw.WithRequestDelay(500*time.Millisecond),
		rdw.WithRequestDelayJitter(100*time.Millisecond),
	)

	mustFetch(t, client)
	assertSleeps(t, clock, []time.Duration{})

	mustFetch(t, client)
	mustFetch(t, client)

	sleeps := clock.SleepCalls()
	assertEqual(t, len(sleeps), 2)

	for _, sleep := range sleeps {
		if sleep < 500*time.Millisecond || sleep > 600*time.Millisecond {
			t.Fatalf("sleep = %v", sleep)
		}
	}
}

func TestRequestDelayWithoutJitterIsExact(t *testing.T) {
	t.Parallel()

	client, _, clock := responses(
		t,
		[]*rdw.Response{emptyResponse(), emptyResponse()},
		rdw.WithRequestDelay(500*time.Millisecond),
	)

	mustFetch(t, client)
	mustFetch(t, client)

	assertSleeps(t, clock, millis(500))
}

func TestWindowLimitErrorsUntilStatsAreReset(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{emptyResponse(), emptyResponse(), emptyResponse()},
		rdw.WithMaxRequestsPerWindow(2),
	)

	mustFetch(t, client)
	mustFetch(t, client)

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindClient)
	assertContains(t, err.Message, "ResetStats()")
	assertEqual(t, spy.count(), 2)

	client.ResetStats()
	assertEqual(t, mustFetch(t, client), 0)
}

func TestFollowsRedirectsAndResetsTheAttemptCounter(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(500, ""),
			rdw.NewResponse(302, "").WithHeader("Location", "/moved/one.json?x=1"),
			rdw.NewResponse(500, ""),
			rdw.NewResponse(200, `[{"a":1}]`),
		},
		rdw.WithMaxRetries(1),
	)

	assertEqual(t, mustFetch(t, client), 1)
	assertEqual(t, spy.last(t).URL(), "https://opendata.rdw.nl/moved/one.json?x=1")
}

func TestRedirectsToAnotherHostKeepTheOriginAndDropDefaultPorts(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{
			rdw.NewResponse(301, "").WithHeader("Location", "https://other.test:443/a%20b?k=v+w&&flag"),
			rdw.NewResponse(307, "").WithHeader("Location", "http://plain.test:80/c"),
			rdw.NewResponse(308, "").WithHeader("Location", "https://alt.test:8443/d?bad=%zz"),
			rdw.NewResponse(200, "[]"),
		},
	)

	mustFetch(t, client)

	assertEqual(t, spy.at(t, 1).URL(), "https://other.test/a%20b?k=v%20w&flag=")
	assertEqual(t, spy.at(t, 2).URL(), "http://plain.test/c")
	assertEqual(t, spy.at(t, 3).URL(), "https://alt.test:8443/d?bad=%25zz")
}

func TestRedirectWithAnUnparsableLocationFails(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{rdw.NewResponse(302, "").WithHeader("Location", "http://[::1")})

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindClient)
	assertEqual(t, err.Code, 302)
}

func TestRedirectWithoutLocationFails(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{rdw.NewResponse(302, "")})

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindClient)
	assertEqual(t, err.Code, 302)
	assertContains(t, err.Message, "Location")
}

func TestRedirectLimitIsEnforced(t *testing.T) {
	t.Parallel()

	list := make([]*rdw.Response, 0, 7)
	for index := range 7 {
		list = append(list, rdw.NewResponse(301, "").WithHeader("Location", "/next"+string(rune('0'+index))))
	}

	client, spy, _ := responses(t, list)

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindClient)
	assertContains(t, err.Message, "redirect limit")
	assertEqual(t, spy.count(), 6)
}

func TestCookiesAreCapturedReplayedDeletedAndResetOn403(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{
			emptyResponse().WithHeader("Set-Cookie", "a=1; Path=/").WithHeader("Set-Cookie", "b=2").
				WithHeader("Set-Cookie", "=ignored").WithHeader("Set-Cookie", "c"),
			emptyResponse().WithHeader("Set-Cookie", "b=").WithHeader("Set-Cookie", "a=9"),
			rdw.NewResponse(403, ""),
			emptyResponse(),
		},
		rdw.WithMaxRetries(1),
	)

	mustFetch(t, client)

	if _, ok := spy.at(t, 0).Header("Cookie"); ok {
		t.Fatal("first request carried a cookie")
	}

	mustFetch(t, client)

	cookie, _ := spy.at(t, 1).Header("Cookie")
	assertEqual(t, cookie, "a=1; b=2")

	mustFetch(t, client)

	cookie, _ = spy.at(t, 2).Header("Cookie")
	assertEqual(t, cookie, "a=9")

	if _, ok := spy.at(t, 3).Header("Cookie"); ok {
		t.Fatal("cookie survived the 403 session reset")
	}

	assertEqual(t, client.Stats().SessionResets, uint64(1))
}

func TestResetSessionClearsCookiesAndCounts(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{emptyResponse().WithHeader("Set-Cookie", "a=1"), emptyResponse()},
	)

	mustFetch(t, client)
	client.ResetSession()
	mustFetch(t, client)

	if _, ok := spy.at(t, 1).Header("Cookie"); ok {
		t.Fatal("cookie survived ResetSession")
	}

	assertEqual(t, client.Stats().SessionResets, uint64(1))
}

func TestStatus204MapsToAnEmptyResult(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{rdw.NewResponse(204, "")})

	assertEqual(t, mustFetch(t, client), 0)
	assertEqual(t, client.Stats().Successes, uint64(1))
}

func TestStatus410And404MapToTypedErrors(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{rdw.NewResponse(410, "g"), rdw.NewResponse(404, "n")})

	gone := failedFetch(t, client)
	missing := failedFetch(t, client)

	assertEqual(t, gone.Kind, rdw.KindGone)
	assertEqual(t, gone.Body, "g")
	assertEqual(t, gone.Code, 410)
	assertEqual(t, rdw.IsGone(gone) && rdw.IsNotFound(gone), true)
	assertEqual(t, errors.Is(gone, rdw.ErrNotFound) && errors.Is(gone, rdw.ErrGone), true)
	assertEqual(t, errors.Is(gone, rdw.ErrClient), false)

	assertEqual(t, missing.Kind, rdw.KindNotFound)
	assertEqual(t, missing.Body, "n")
	assertEqual(t, missing.Code, 404)
	assertEqual(t, rdw.IsNotFound(missing) && !rdw.IsGone(missing), true)

	stats := client.Stats()
	assertEqual(t, stats.ContentFailures, uint64(2))
	assertEqual(t, stats.Failures, uint64(0))
}

func TestOther4xxIsAContentFailureAnd5xxAFailure(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{rdw.NewResponse(400, "bad"), rdw.NewResponse(502, "")})

	assertEqual(t, failedFetch(t, client).Code, 400)
	assertEqual(t, failedFetch(t, client).Code, 502)

	stats := client.Stats()
	assertEqual(t, stats.ContentFailures, uint64(1))
	assertEqual(t, stats.Failures, uint64(1))
	assertEqual(t, stats.Requests, uint64(2))
	assertEqual(t, stats.Successes, uint64(0))
	assertEqual(t, stats.LastRequestAt.IsZero(), false)
}

func TestJSONDecodingErrorsStayTyped(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{rdw.NewResponse(200, "{nope")})

	err := failedFetch(t, client)

	assertEqual(t, err.Kind, rdw.KindInvalidResponse)
	assertContains(t, err.Message, "decode")
}

func TestResetStatsZeroesTheCounters(t *testing.T) {
	t.Parallel()

	client, _, _ := responses(t, []*rdw.Response{emptyResponse()})
	mustFetch(t, client)

	client.ResetStats()

	assertEqual(t, client.Stats(), rdw.Stats{})
}

func TestDefaultHeadersAreMergedOverTheBuiltInOnes(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(
		t,
		[]*rdw.Response{emptyResponse()},
		rdw.WithAppToken("tok"),
		rdw.WithDefaultHeaders(map[string]string{"X-Extra": "yes", "accept": "text/json"}),
	)

	mustFetch(t, client)

	request := spy.last(t)

	for name, want := range map[string]string{"X-Extra": "yes", "Accept": "text/json", "X-App-Token": "tok"} {
		got, ok := request.Header(name)
		if !ok || got != want {
			t.Fatalf("header %s = %q, %v; want %q", name, got, ok, want)
		}
	}

	accepts := 0

	for _, pair := range request.Headers {
		if pair.Name == "Accept" || pair.Name == "accept" {
			accepts++
		}
	}

	assertEqual(t, accepts, 1)
}

func TestCancellationAbortsBeforeTheRequest(t *testing.T) {
	t.Parallel()

	client, spy, _ := responses(t, []*rdw.Response{emptyResponse()})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := client.GetRows(ctx, "abcd-1234", rdw.SoQLParams{})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	assertEqual(t, spy.count(), 0)
}

type cancellingTransport struct {
	cancel context.CancelFunc
}

func (c cancellingTransport) Do(ctx context.Context, _ *rdw.Request) (*rdw.Response, error) {
	c.cancel()

	return nil, ctx.Err()
}

func TestCancellationDuringARequestIsNotRetried(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithCancel(context.Background())
	clock := rdwtest.NewFakeClock()

	client, err := rdw.NewSocrataClient(
		rdw.WithTransport(cancellingTransport{cancel: cancel}),
		rdw.WithClock(clock),
		rdw.WithMaxRetries(3),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetRows(ctx, "abcd-1234", rdw.SoQLParams{})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	assertEqual(t, client.Stats().Retries, uint64(0))
	assertSleeps(t, clock, []time.Duration{})
}

type abortingClock struct{}

func (abortingClock) Now() time.Time {
	return time.Unix(rdwtest.DefaultStart, 0)
}

func (abortingClock) Sleep(context.Context, time.Duration) error {
	return context.Canceled
}

func TestCancellationDuringASleepAbortsTheRetries(t *testing.T) {
	t.Parallel()

	spy := newSpy(rdw.NewResponse(500, ""), emptyResponse())

	client, err := rdw.NewSocrataClient(
		rdw.WithTransport(spy),
		rdw.WithClock(abortingClock{}),
		rdw.WithMaxRetries(1),
		rdw.WithRetryDelay(time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.GetRows(context.Background(), "abcd-1234", rdw.SoQLParams{})

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	assertEqual(t, spy.count(), 1)
}

func TestRequestDelayCancellationAbortsTheOperation(t *testing.T) {
	t.Parallel()

	spy := newSpy(emptyResponse(), emptyResponse())

	client, err := rdw.NewSocrataClient(
		rdw.WithTransport(spy),
		rdw.WithClock(abortingClock{}),
		rdw.WithRequestDelay(time.Second),
	)
	if err != nil {
		t.Fatal(err)
	}

	mustFetch(t, client)

	_, err = fetch(client)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("error = %v, want context.Canceled", err)
	}

	assertEqual(t, spy.count(), 1)
}

func TestFakeClockSleepHonoursACancelledContext(t *testing.T) {
	t.Parallel()

	clock := rdwtest.NewFakeClock()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if err := clock.Sleep(ctx, time.Second); !errors.Is(err, context.Canceled) {
		t.Fatalf("Sleep error = %v", err)
	}

	assertSleeps(t, clock, []time.Duration{})
}

func TestConcurrentOperationsKeepConsistentStats(t *testing.T) {
	t.Parallel()

	const operations = 20

	list := make([]*rdw.Response, 0, operations)
	for range operations {
		list = append(list, emptyResponse())
	}

	client, _, _ := responses(t, list)

	done := make(chan struct{}, operations)

	for range operations {
		go func() {
			_, _ = fetch(client)

			done <- struct{}{}
		}()
	}

	for range operations {
		<-done
	}

	stats := client.Stats()
	assertEqual(t, stats.Requests, uint64(operations))
	assertEqual(t, stats.Successes, uint64(operations))
}
