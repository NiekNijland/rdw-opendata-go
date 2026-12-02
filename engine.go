package rdw

import (
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxRedirects      = 5
	maxRetryAfter     = 60 * time.Second
	maxBackoffShift   = 30
	jitterDivisor     = 4
	windowLimitFormat = "RDW request window limit exceeded; call ResetStats() before sending more requests."
)

type stepKind uint8

const (
	stepFinish stepKind = iota + 1
	stepRetry
	stepRedirect
)

type step struct {
	err        error
	next       *Request
	body       string
	retryAfter time.Duration
	kind       stepKind
}

type engineState struct {
	cookies        []Pair
	stats          Stats
	operationCount uint64
}

// engine wraps a Transport with the shared resilience behaviour: request
// delay, retry with backoff, redirects, cookies, the request window and stats.
type engine struct {
	transport            Transport
	clock                Clock
	random               Rand
	defaultHeaders       []Pair
	state                engineState
	maxRequestsPerWindow uint64
	retryDelay           time.Duration
	requestDelay         time.Duration
	requestDelayJitter   time.Duration
	maxRetries           int
	mu                   sync.Mutex
}

func newEngine(current settings) *engine {
	headers := make([]Pair, 0, len(current.DefaultHeaders))
	for name, value := range current.DefaultHeaders {
		headers = append(headers, Pair{Name: name, Value: value})
	}

	sort.Slice(headers, func(i, j int) bool { return headers[i].Name < headers[j].Name })

	return &engine{
		transport:            current.transport,
		clock:                current.clock,
		random:               current.random,
		defaultHeaders:       headers,
		maxRetries:           current.MaxRetries,
		retryDelay:           current.RetryDelay,
		requestDelay:         current.RequestDelay,
		requestDelayJitter:   current.RequestDelayJitter,
		maxRequestsPerWindow: current.MaxRequestsPerWindow,
	}
}

func (e *engine) with(apply func(*engineState)) {
	e.mu.Lock()
	defer e.mu.Unlock()

	apply(&e.state)
}

func (e *engine) stats() Stats {
	e.mu.Lock()
	defer e.mu.Unlock()

	return e.state.stats
}

func (e *engine) resetStats() {
	e.with(func(s *engineState) {
		s.operationCount = 0
		s.stats = Stats{}
	})
}

func (e *engine) resetSession() {
	e.with(func(s *engineState) {
		s.cookies = nil
		s.stats.SessionResets++
	})
}

func (e *engine) get(ctx context.Context, request *Request) (string, error) {
	if err := e.applyRequestDelay(ctx); err != nil {
		return "", err
	}

	e.with(func(s *engineState) { s.operationCount++ })

	attempt := 0
	redirects := 0
	current := request

	for {
		attempt++

		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("request aborted: %w", err)
		}

		outgoing := e.buildRequest(current)
		if err := e.trackRequestAttempt(); err != nil {
			return "", err
		}

		var next step

		response, err := e.transport.Do(ctx, outgoing)
		if err != nil {
			next = e.handleSendError(ctx, err, attempt)
		} else {
			next = e.handleResponse(current, response, attempt, redirects)
		}

		switch next.kind {
		case stepFinish:
			return next.body, next.err
		case stepRetry:
			if err := e.applyRetryDelay(ctx, attempt, next.retryAfter); err != nil {
				return "", err
			}
		case stepRedirect:
			current = next.next
			redirects++
			attempt = 0
		}
	}
}

func (e *engine) handleSendError(ctx context.Context, err error, attempt int) step {
	if ctxErr := ctx.Err(); ctxErr != nil {
		return step{kind: stepFinish, err: fmt.Errorf("request aborted: %w", ctxErr)}
	}

	var rdwErr *Error
	if !errors.As(err, &rdwErr) {
		rdwErr = newTransportError(err)
	}

	if rdwErr.Kind == KindTransport && e.shouldRetryAttempt(attempt) {
		e.with(func(s *engineState) { s.stats.Retries++ })

		return step{kind: stepRetry}
	}

	e.with(func(s *engineState) { s.stats.Failures++ })

	return step{kind: stepFinish, err: rdwErr}
}

func (e *engine) handleResponse(current *Request, response *Response, attempt, redirects int) step {
	e.captureSessionCookies(response)

	status := response.Status

	if isRedirectStatus(status) {
		return e.followRedirect(current, response, redirects)
	}

	if shouldRetryStatus(status) && e.shouldRetryAttempt(attempt) {
		if status == http.StatusForbidden {
			e.resetSession()
		}

		e.with(func(s *engineState) { s.stats.Retries++ })

		return step{kind: stepRetry, retryAfter: e.retryAfterDelay(status, response)}
	}

	body, err := e.finish(status, response)

	return step{kind: stepFinish, body: body, err: err}
}

func (e *engine) followRedirect(current *Request, response *Response, redirects int) step {
	next, ok := resolveRedirect(current, response)
	if !ok {
		e.with(func(s *engineState) { s.stats.Failures++ })

		return step{
			kind: stepFinish,
			err:  newClientError("RDW redirect response missing Location header", response.Status),
		}
	}

	if redirects >= maxRedirects {
		e.with(func(s *engineState) { s.stats.Failures++ })

		return step{
			kind: stepFinish,
			err:  newClientError("RDW redirect limit exceeded", response.Status),
		}
	}

	return step{kind: stepRedirect, next: next}
}

func (e *engine) finish(status int, response *Response) (string, error) {
	switch status {
	case http.StatusNoContent:
		e.with(func(s *engineState) { s.stats.Successes++ })

		return "{}", nil
	case http.StatusOK:
		e.with(func(s *engineState) { s.stats.Successes++ })

		return response.Body, nil
	}

	if status >= http.StatusInternalServerError {
		e.with(func(s *engineState) { s.stats.Failures++ })
	} else {
		e.with(func(s *engineState) { s.stats.ContentFailures++ })
	}

	switch status {
	case http.StatusTooManyRequests:
		retryAfter, ok := e.readRetryAfter(response)

		return "", NewRateLimitError(retryAfter, ok, response.Body)
	case http.StatusGone:
		return "", newGoneError(response.Body)
	case http.StatusNotFound:
		return "", newNotFoundError(response.Body)
	default:
		return "", NewHTTPError(status, response.Body)
	}
}

func (e *engine) shouldRetryAttempt(attempt int) bool {
	return attempt <= e.maxRetries
}

func (e *engine) applyRetryDelay(ctx context.Context, attempt int, retryAfter time.Duration) error {
	var delay time.Duration

	if e.retryDelay > 0 {
		shift := min(max(attempt-1, 0), maxBackoffShift)
		factor := int64(1) << shift

		base := time.Duration(math.MaxInt64 / 2)
		if int64(e.retryDelay) <= math.MaxInt64/2/factor {
			base = time.Duration(int64(e.retryDelay) * factor)
		}

		jitter := base / jitterDivisor
		delay = max(base+e.randomBetween(-jitter, jitter), 0)
	}

	delay = max(delay, retryAfter)
	if delay <= 0 {
		return nil
	}

	return e.sleep(ctx, delay)
}

func (e *engine) retryAfterDelay(status int, response *Response) time.Duration {
	if status != http.StatusTooManyRequests && status != http.StatusServiceUnavailable {
		return 0
	}

	delay, ok := e.readRetryAfter(response)
	if !ok {
		return 0
	}

	return min(delay, maxRetryAfter)
}

func (e *engine) readRetryAfter(response *Response) (time.Duration, bool) {
	header, _ := response.Header("Retry-After")

	value := strings.TrimSpace(header)
	if value == "" {
		return 0, false
	}

	if isDigits(value) {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return 0, false
		}

		return secondsToDuration(seconds), true
	}

	target, ok := parseHTTPDate(value)
	if !ok {
		return 0, false
	}

	remaining := target.Sub(e.clock.Now())
	if remaining <= 0 {
		return 0, true
	}

	return remaining.Truncate(time.Second) + ceilSecond(remaining), true
}

func ceilSecond(d time.Duration) time.Duration {
	if d%time.Second == 0 {
		return 0
	}

	return time.Second
}

func secondsToDuration(seconds uint64) time.Duration {
	if seconds > uint64(math.MaxInt64/int64(time.Second)) {
		return time.Duration(math.MaxInt64)
	}

	return time.Duration(seconds) * time.Second
}

func isDigits(value string) bool {
	for index := range len(value) {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}

	return value != ""
}

func parseHTTPDate(value string) (time.Time, bool) {
	if parsed, err := http.ParseTime(value); err == nil {
		return parsed, true
	}

	if parsed, err := time.Parse(time.RFC1123Z, value); err == nil {
		return parsed, true
	}

	return time.Time{}, false
}

func (e *engine) applyRequestDelay(ctx context.Context) error {
	var skip bool

	e.with(func(s *engineState) { skip = s.operationCount == 0 })

	if skip || e.requestDelay == 0 {
		return nil
	}

	return e.sleep(ctx, e.requestDelay+e.randomBetween(0, e.requestDelayJitter))
}

func (e *engine) sleep(ctx context.Context, d time.Duration) error {
	if err := e.clock.Sleep(ctx, d); err != nil {
		return fmt.Errorf("request aborted: %w", err)
	}

	e.with(func(s *engineState) { s.stats.TotalSleep += d })

	return nil
}

// randomBetween returns a random duration in [minimum, maximum].
func (e *engine) randomBetween(minimum, maximum time.Duration) time.Duration {
	if maximum <= minimum {
		return minimum
	}

	span := int64(maximum) - int64(minimum) + 1
	if span <= 0 {
		return minimum
	}

	return minimum + time.Duration(e.random.Int64N(span))
}

func (e *engine) trackRequestAttempt() error {
	now := e.clock.Now()

	var exceeded bool

	e.with(func(s *engineState) {
		s.stats.Requests++
		s.stats.LastRequestAt = now

		exceeded = e.maxRequestsPerWindow > 0 && s.stats.Requests > e.maxRequestsPerWindow
		if exceeded {
			s.stats.Failures++
		}
	})

	if exceeded {
		return newClientError(windowLimitFormat, 0)
	}

	return nil
}

func (e *engine) buildRequest(request *Request) *Request {
	outgoing := &Request{
		BaseURL: request.BaseURL,
		Path:    request.Path,
		Query:   slices.Clone(request.Query),
		Headers: slices.Clone(request.Headers),
	}

	for _, header := range e.defaultHeaders {
		outgoing.Headers = withoutHeader(outgoing.Headers, header.Name)
		outgoing.Headers = append(outgoing.Headers, header)
	}

	var cookie string

	e.with(func(s *engineState) {
		pairs := make([]string, 0, len(s.cookies))
		for _, entry := range s.cookies {
			pairs = append(pairs, entry.Name+"="+entry.Value)
		}

		cookie = strings.Join(pairs, "; ")
	})

	if cookie != "" {
		outgoing.Headers = withoutHeader(outgoing.Headers, "Cookie")
		outgoing.Headers = append(outgoing.Headers, Pair{Name: "Cookie", Value: cookie})
	}

	return outgoing
}

func withoutHeader(headers []Pair, name string) []Pair {
	return slices.DeleteFunc(headers, func(pair Pair) bool {
		return strings.EqualFold(pair.Name, name)
	})
}

func (e *engine) captureSessionCookies(response *Response) {
	e.with(func(s *engineState) {
		for _, header := range response.Headers {
			if !strings.EqualFold(header.Name, "Set-Cookie") {
				continue
			}

			pair, _, _ := strings.Cut(header.Value, ";")
			name, value, _ := strings.Cut(pair, "=")
			name, value = strings.TrimSpace(name), strings.TrimSpace(value)

			switch {
			case name == "":
			case value == "":
				s.cookies = slices.DeleteFunc(s.cookies, func(entry Pair) bool { return entry.Name == name })
			default:
				setCookie(s, name, value)
			}
		}
	})
}

func setCookie(s *engineState, name, value string) {
	for index := range s.cookies {
		if s.cookies[index].Name == name {
			s.cookies[index].Value = value

			return
		}
	}

	s.cookies = append(s.cookies, Pair{Name: name, Value: value})
}

func shouldRetryStatus(status int) bool {
	return status == http.StatusForbidden || status == http.StatusTooManyRequests ||
		status >= http.StatusInternalServerError
}

func isRedirectStatus(status int) bool {
	switch status {
	case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return true
	default:
		return false
	}
}

func resolveRedirect(current *Request, response *Response) (*Request, bool) {
	header, _ := response.Header("Location")

	location := strings.TrimSpace(header)
	if location == "" {
		return nil, false
	}

	base, err := url.Parse(current.URL())
	if err != nil {
		return nil, false
	}

	target, err := base.Parse(location)
	if err != nil {
		return nil, false
	}

	return &Request{
		BaseURL: origin(target),
		Path:    strings.TrimLeft(target.EscapedPath(), "/"),
		Query:   parseQueryPairs(target.RawQuery),
		Headers: slices.Clone(current.Headers),
	}, true
}

func origin(target *url.URL) string {
	host := target.Host

	switch {
	case target.Scheme == "http" && strings.HasSuffix(host, ":80"):
		host = strings.TrimSuffix(host, ":80")
	case target.Scheme == "https" && strings.HasSuffix(host, ":443"):
		host = strings.TrimSuffix(host, ":443")
	}

	return target.Scheme + "://" + host
}

func parseQueryPairs(raw string) []Pair {
	var pairs []Pair

	for segment := range strings.SplitSeq(raw, "&") {
		if segment == "" {
			continue
		}

		name, value, _ := strings.Cut(segment, "=")

		decodedName, errName := url.QueryUnescape(name)
		decodedValue, errValue := url.QueryUnescape(value)

		if errName != nil || errValue != nil {
			decodedName, decodedValue = name, value
		}

		pairs = append(pairs, Pair{Name: decodedName, Value: decodedValue})
	}

	return pairs
}
