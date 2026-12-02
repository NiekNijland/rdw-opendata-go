package rdw

import "time"

// Stats holds the request statistics of a client.
type Stats struct {
	// LastRequestAt is the time of the last request attempt, zero when there was none.
	LastRequestAt time.Time
	// TotalSleep is the total time slept for delays and retries.
	TotalSleep time.Duration
	// Requests is the number of HTTP requests attempted, including retries and redirects.
	Requests uint64
	// Successes is the number of operations that ended in a successful response.
	Successes uint64
	// Failures counts transport style failures: network errors, HTTP 5xx and the window limit.
	Failures uint64
	// ContentFailures counts HTTP 4xx answers.
	ContentFailures uint64
	// Retries is the number of retried attempts.
	Retries uint64
	// SessionResets is the number of session cookie resets.
	SessionResets uint64
}
