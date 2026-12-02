package rdw

import (
	"fmt"
	"math/rand/v2"
	"net/url"
	"time"
)

// Defaults of a freshly created client.
const (
	// DefaultBaseURL is the default Socrata host.
	DefaultBaseURL = "https://opendata.rdw.nl"
	// DefaultUserAgent is the default User-Agent header value.
	DefaultUserAgent = "nieknijland/rdw-opendata-go"
	// DefaultRequestTimeout is the default per-request timeout.
	DefaultRequestTimeout = 10 * time.Second
	// DefaultRetryDelay is the default base backoff.
	DefaultRetryDelay = 200 * time.Millisecond
)

// Config holds the settings of the HTTP layer: app token, base URL, user
// agent, timeout and resilience options. Build one with options passed to
// New or NewSocrataClient and read it back with the Config methods.
type Config struct {
	// DefaultHeaders are merged over Accept, User-Agent and X-App-Token.
	DefaultHeaders map[string]string
	// AppToken is the optional Socrata app token, sent as X-App-Token. It raises the rate limit.
	AppToken string
	// BaseURL is the base URL of the Socrata host.
	BaseURL string
	// UserAgent is the value of the User-Agent header.
	UserAgent string
	// ProxyURL is an optional proxy URL using http://, https:// or socks5://.
	ProxyURL string
	// MaxRequestsPerWindow is the number of requests allowed before ResetStats must be called, 0 for unlimited.
	MaxRequestsPerWindow uint64
	// RequestTimeout is the per-request timeout, it must be greater than zero.
	RequestTimeout time.Duration
	// RetryDelay is the base backoff, doubled per attempt with 25% jitter. 0 disables the backoff.
	RetryDelay time.Duration
	// RequestDelay is the delay between operations, never before the first one.
	RequestDelay time.Duration
	// RequestDelayJitter is the random extra delay (0 to this value) added to the request delay.
	RequestDelayJitter time.Duration
	// MaxRetries is the number of retries on transport errors and HTTP 403, 429 and 5xx responses. 0 means a single attempt.
	MaxRetries int
}

func defaultConfig() Config {
	return Config{
		BaseURL:        DefaultBaseURL,
		UserAgent:      DefaultUserAgent,
		RequestTimeout: DefaultRequestTimeout,
		RetryDelay:     DefaultRetryDelay,
	}
}

// DefaultConfig returns the configuration of a client created without options.
func DefaultConfig() Config {
	return defaultConfig()
}

// Rand is the source of randomness for backoff and request delay jitter.
// Both *rand.Rand from math/rand/v2 and test doubles satisfy it.
type Rand interface {
	// Int64N returns a random number in [0, n). It is only called with n > 0.
	Int64N(n int64) int64
}

type globalRand struct{}

func (globalRand) Int64N(n int64) int64 {
	return rand.Int64N(n) //nolint:gosec // jitter does not need a cryptographic source
}

type settings struct {
	transport Transport
	clock     Clock
	random    Rand
	Config
}

// Option configures New and NewSocrataClient.
type Option func(*settings)

// WithAppToken sets the Socrata app token.
func WithAppToken(token string) Option {
	return func(s *settings) { s.AppToken = token }
}

// WithBaseURL sets the base URL.
func WithBaseURL(baseURL string) Option {
	return func(s *settings) { s.BaseURL = baseURL }
}

// WithUserAgent sets the user agent.
func WithUserAgent(userAgent string) Option {
	return func(s *settings) { s.UserAgent = userAgent }
}

// WithRequestTimeout sets the per-request timeout.
func WithRequestTimeout(timeout time.Duration) Option {
	return func(s *settings) { s.RequestTimeout = timeout }
}

// WithMaxRetries sets the maximum number of retries.
func WithMaxRetries(retries int) Option {
	return func(s *settings) { s.MaxRetries = retries }
}

// WithRetryDelay sets the base retry delay. Zero disables the backoff.
func WithRetryDelay(delay time.Duration) Option {
	return func(s *settings) { s.RetryDelay = delay }
}

// WithDefaultHeaders replaces the extra default request headers. The map is copied.
func WithDefaultHeaders(headers map[string]string) Option {
	return func(s *settings) {
		s.DefaultHeaders = make(map[string]string, len(headers))
		for name, value := range headers {
			s.DefaultHeaders[name] = value
		}
	}
}

// WithRequestDelay sets the delay between operations.
func WithRequestDelay(delay time.Duration) Option {
	return func(s *settings) { s.RequestDelay = delay }
}

// WithRequestDelayJitter sets the random jitter added to the request delay.
func WithRequestDelayJitter(jitter time.Duration) Option {
	return func(s *settings) { s.RequestDelayJitter = jitter }
}

// WithMaxRequestsPerWindow sets the maximum number of requests per window, 0 for unlimited.
func WithMaxRequestsPerWindow(requests uint64) Option {
	return func(s *settings) { s.MaxRequestsPerWindow = requests }
}

// WithProxyURL sets the proxy URL of the default transport.
func WithProxyURL(proxyURL string) Option {
	return func(s *settings) { s.ProxyURL = proxyURL }
}

// WithTransport replaces the HTTP transport, for tests or custom HTTP stacks.
// The transport must not follow redirects itself.
func WithTransport(transport Transport) Option {
	return func(s *settings) { s.transport = transport }
}

// WithClock replaces the clock used for sleeping and time.
func WithClock(clock Clock) Option {
	return func(s *settings) { s.clock = clock }
}

// WithRand replaces the source of randomness used for backoff and request delay jitter.
func WithRand(random Rand) Option {
	return func(s *settings) { s.random = random }
}

func newSettings(options []Option) (settings, error) {
	current := settings{Config: defaultConfig(), clock: systemClock{}, random: globalRand{}}
	for _, option := range options {
		option(&current)
	}

	if err := current.Validate(); err != nil {
		return settings{}, err
	}

	if current.transport == nil {
		transport, err := newHTTPTransport(current.Config)
		if err != nil {
			return settings{}, err
		}

		current.transport = transport
	}

	return current, nil
}

// Validate checks the options.
//
// It returns an error matching ErrInvalidConfig when the timeout is not
// positive, a duration or count is negative, or the proxy URL does not use
// http://, https:// or socks5:// with a host.
func (c Config) Validate() error {
	if c.RequestTimeout <= 0 {
		return newConfigError("timeout must be greater than 0")
	}

	if c.MaxRetries < 0 {
		return newConfigError("max_retries must not be negative")
	}

	if c.RetryDelay < 0 || c.RequestDelay < 0 || c.RequestDelayJitter < 0 {
		return newConfigError("delays must not be negative")
	}

	if c.ProxyURL == "" {
		return nil
	}

	proxy, err := url.Parse(c.ProxyURL)
	if err != nil {
		return newConfigError(fmt.Sprintf("proxy_url must be a valid URL: %v", err))
	}

	switch proxy.Scheme {
	case "http", "https", "socks5":
	default:
		return newConfigError("proxy_url must use http://, https:// or socks5:// with a host")
	}

	if proxy.Hostname() == "" {
		return newConfigError("proxy_url must use http://, https:// or socks5:// with a host")
	}

	return nil
}
