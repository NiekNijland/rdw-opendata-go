package rdw

import (
	"errors"
	"fmt"
	"net/http"
	"time"
)

// Kind classifies an Error.
type Kind uint8

// The kinds of Error.
const (
	// KindHTTP is a non-2xx response other than 404, 410 and 429.
	KindHTTP Kind = iota + 1
	// KindNotFound is an HTTP 404 response.
	KindNotFound
	// KindGone is an HTTP 410 response.
	KindGone
	// KindClient is an invalid configuration, a redirect failure or the request window limit.
	KindClient
	// KindRateLimit is an HTTP 429 response after the retries were exhausted.
	KindRateLimit
	// KindTransport is a request that never produced a response (DNS, TLS, timeout, ...).
	KindTransport
	// KindInvalidResponse is a response that is not shaped the way Socrata documents it.
	KindInvalidResponse
	// KindDatasetIDNotFound is a lookup of a Socrata id nobody registered.
	KindDatasetIDNotFound
	// KindDatasetNameNotFound is a lookup of a public name nobody registered.
	KindDatasetNameNotFound
	// KindInvalidQuery is a query builder argument that cannot be encoded.
	KindInvalidQuery
	// KindInvalidSchema is a dataset schema or vocabulary that is internally inconsistent.
	KindInvalidSchema
	// KindMissingRelationKey is a relation whose source record lacks a join key.
	KindMissingRelationKey
)

// Sentinel errors for errors.Is. ErrGone is also an ErrNotFound.
var (
	// ErrHTTP matches a non-2xx response other than 404, 410 and 429.
	ErrHTTP = errors.New("rdw: http error")
	// ErrNotFound matches HTTP 404 and 410 responses.
	ErrNotFound = errors.New("rdw: not found")
	// ErrGone matches HTTP 410 responses.
	ErrGone = errors.New("rdw: gone")
	// ErrClient matches invalid configuration, redirect failures and the request window limit.
	ErrClient = errors.New("rdw: client error")
	// ErrInvalidConfig matches an invalid configuration. It is also an ErrClient.
	ErrInvalidConfig = errors.New("rdw: invalid configuration")
	// ErrRateLimit matches HTTP 429 responses once the retries are exhausted.
	ErrRateLimit = errors.New("rdw: rate limit exceeded")
	// ErrTransport matches requests that never produced a response.
	ErrTransport = errors.New("rdw: transport error")
	// ErrInvalidResponse matches responses that are not shaped the way Socrata documents.
	ErrInvalidResponse = errors.New("rdw: invalid response")
	// ErrDatasetNotFound matches lookups of an unregistered dataset id or public name.
	ErrDatasetNotFound = errors.New("rdw: dataset not found")
	// ErrInvalidQuery matches query builder arguments that cannot be encoded.
	ErrInvalidQuery = errors.New("rdw: invalid query")
	// ErrInvalidSchema matches inconsistent dataset schemas and vocabularies.
	ErrInvalidSchema = errors.New("rdw: invalid schema")
	// ErrMissingRelationKey matches relations whose source record lacks a join key.
	ErrMissingRelationKey = errors.New("rdw: missing relation key")
)

// Error is everything that can go wrong while talking to RDW or building a query.
//
// Rate limiting has its own kind so callers can back off using RetryAfter.
type Error struct {
	// Cause is the underlying error, if any.
	Cause error
	// Message is the human readable message.
	Message string
	// Body is the raw response body of HTTP, 404, 410 and rate limit errors.
	Body string
	// RetryAfter is how long RDW asked the caller to wait, valid when HasRetryAfter is set.
	RetryAfter time.Duration
	// Code is the HTTP status code when the error originated from a response, otherwise 0.
	Code int
	// Kind classifies the error.
	Kind Kind
	// HasRetryAfter reports whether RetryAfter is set.
	HasRetryAfter bool
}

// Error implements the error interface.
func (e *Error) Error() string {
	return e.Message
}

// Unwrap returns the underlying cause.
func (e *Error) Unwrap() error {
	return e.Cause
}

// Is implements the sentinel hierarchy: a Gone error is also a NotFound error.
func (e *Error) Is(target error) bool {
	return e.isResponseSentinel(target) || e.isLocalSentinel(target)
}

func (e *Error) isResponseSentinel(target error) bool {
	switch {
	case errors.Is(target, ErrHTTP):
		return e.Kind == KindHTTP
	case errors.Is(target, ErrNotFound):
		return e.Kind == KindNotFound || e.Kind == KindGone
	case errors.Is(target, ErrGone):
		return e.Kind == KindGone
	case errors.Is(target, ErrClient):
		return e.Kind == KindClient
	case errors.Is(target, ErrRateLimit):
		return e.Kind == KindRateLimit
	case errors.Is(target, ErrTransport):
		return e.Kind == KindTransport
	default:
		return false
	}
}

func (e *Error) isLocalSentinel(target error) bool {
	switch {
	case errors.Is(target, ErrInvalidResponse):
		return e.Kind == KindInvalidResponse
	case errors.Is(target, ErrDatasetNotFound):
		return e.Kind == KindDatasetIDNotFound || e.Kind == KindDatasetNameNotFound
	case errors.Is(target, ErrInvalidQuery):
		return e.Kind == KindInvalidQuery
	case errors.Is(target, ErrInvalidSchema):
		return e.Kind == KindInvalidSchema
	case errors.Is(target, ErrMissingRelationKey):
		return e.Kind == KindMissingRelationKey
	default:
		return false
	}
}

// ResponseBody returns the raw response body for HTTP, 404, 410 and rate limit errors.
func (e *Error) ResponseBody() (string, bool) {
	switch e.Kind {
	case KindHTTP, KindNotFound, KindGone, KindRateLimit:
		return e.Body, true
	case KindClient, KindTransport, KindInvalidResponse, KindDatasetIDNotFound,
		KindDatasetNameNotFound, KindInvalidQuery, KindInvalidSchema, KindMissingRelationKey:
		return "", false
	default:
		return "", false
	}
}

func newClientError(message string, code int) *Error {
	return &Error{Kind: KindClient, Message: message, Code: code}
}

func newConfigError(message string) *Error {
	return &Error{Kind: KindClient, Message: message, Cause: ErrInvalidConfig}
}

func newNotFoundError(body string) *Error {
	return &Error{Kind: KindNotFound, Message: "RDW returned HTTP 404.", Code: http.StatusNotFound, Body: body}
}

func newGoneError(body string) *Error {
	return &Error{Kind: KindGone, Message: "RDW returned HTTP 410.", Code: http.StatusGone, Body: body}
}

func newTransportError(cause error) *Error {
	return &Error{
		Kind:    KindTransport,
		Message: "RDW request failed: " + cause.Error(),
		Cause:   cause,
	}
}

func newInvalidResponseError(message string) *Error {
	return &Error{Kind: KindInvalidResponse, Message: message}
}

func newInvalidQueryError(message string) *Error {
	return &Error{Kind: KindInvalidQuery, Message: message}
}

func newInvalidSchemaError(message string) *Error {
	return &Error{Kind: KindInvalidSchema, Message: message}
}

func newMissingRelationKeyError(property string) *Error {
	return &Error{
		Kind:    KindMissingRelationKey,
		Message: fmt.Sprintf("Cannot resolve relation: source record property %q is missing.", property),
	}
}

// NewHTTPError returns the error for a non-2xx response other than 404, 410 and 429.
func NewHTTPError(status int, body string) *Error {
	return &Error{
		Kind:    KindHTTP,
		Message: fmt.Sprintf("RDW returned HTTP %d.", status),
		Code:    status,
		Body:    body,
	}
}

// NewRateLimitError returns the error for an HTTP 429 response. Pass
// hasRetryAfter false when RDW sent no usable Retry-After header.
func NewRateLimitError(retryAfter time.Duration, hasRetryAfter bool, body string) *Error {
	return &Error{
		Kind:          KindRateLimit,
		Message:       "RDW rate limit exceeded (HTTP 429).",
		Code:          http.StatusTooManyRequests,
		Body:          body,
		RetryAfter:    retryAfter,
		HasRetryAfter: hasRetryAfter,
	}
}

// NewTransportError returns the error for a request that never produced a
// response. Custom Transport implementations return it, or any other error,
// which the client treats the same way.
func NewTransportError(cause error) *Error {
	return newTransportError(cause)
}

// IsNotFound reports whether err is an HTTP 404 or 410 error.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}

// IsGone reports whether err is an HTTP 410 error.
func IsGone(err error) bool {
	return errors.Is(err, ErrGone)
}

// IsRateLimit reports whether err is an HTTP 429 rate limit error.
func IsRateLimit(err error) bool {
	return errors.Is(err, ErrRateLimit)
}

// RetryAfter returns how long RDW asked the caller to wait, for rate limit errors.
func RetryAfter(err error) (time.Duration, bool) {
	var rdwErr *Error
	if !errors.As(err, &rdwErr) || !rdwErr.HasRetryAfter {
		return 0, false
	}

	return rdwErr.RetryAfter, true
}

// StatusCode returns the HTTP status code of err. Transport failures report 0.
func StatusCode(err error) (int, bool) {
	var rdwErr *Error

	if !errors.As(err, &rdwErr) {
		return 0, false
	}

	switch rdwErr.Kind {
	case KindHTTP, KindClient, KindRateLimit, KindNotFound, KindGone, KindTransport:
		return rdwErr.Code, true
	case KindInvalidResponse, KindDatasetIDNotFound, KindDatasetNameNotFound,
		KindInvalidQuery, KindInvalidSchema, KindMissingRelationKey:
		return 0, false
	default:
		return 0, false
	}
}

// NewInvalidResponseError returns the error for a response that is not shaped
// the way Socrata documents it.
func NewInvalidResponseError(message string) *Error {
	return newInvalidResponseError(message)
}
