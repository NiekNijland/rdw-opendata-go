package rdw

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Pair is a name and a value: a query parameter or a header.
type Pair struct {
	Name  string
	Value string
}

// Request is a GET request to a Socrata host.
type Request struct {
	// BaseURL is the base URL without trailing path, for example https://opendata.rdw.nl.
	BaseURL string
	// Path is the path relative to the base URL, for example resource/m9d7-ebf2.json.
	Path string
	// Query holds the decoded query parameters in the order they are sent.
	Query []Pair
	// Headers holds the request headers.
	Headers []Pair
}

// URL returns the full URL including the percent-encoded query string.
func (r Request) URL() string {
	full := strings.TrimRight(r.BaseURL, "/") + "/" + r.Path
	if len(r.Query) == 0 {
		return full
	}

	encoded := make([]string, 0, len(r.Query))
	for _, pair := range r.Query {
		encoded = append(encoded, percentEncode(pair.Name)+"="+percentEncode(pair.Value))
	}

	return full + "?" + strings.Join(encoded, "&")
}

// Header looks a header up case-insensitively.
func (r Request) Header(name string) (string, bool) {
	return findPair(r.Headers, name)
}

// QueryValue returns the value of the first query parameter with this name.
func (r Request) QueryValue(name string) (string, bool) {
	for _, pair := range r.Query {
		if pair.Name == name {
			return pair.Value, true
		}
	}

	return "", false
}

// Response is a response from a Socrata host.
type Response struct {
	// Body is the response body decoded as text.
	Body string
	// Headers holds the response headers.
	Headers []Pair
	// Status is the HTTP status code.
	Status int
}

// NewResponse returns a response without headers.
func NewResponse(status int, body string) *Response {
	return &Response{Status: status, Body: body}
}

// WithHeader adds a header and returns the response.
func (r *Response) WithHeader(name, value string) *Response {
	r.Headers = append(r.Headers, Pair{Name: name, Value: value})

	return r
}

// Header looks a header up case-insensitively.
func (r *Response) Header(name string) (string, bool) {
	return findPair(r.Headers, name)
}

func findPair(pairs []Pair, name string) (string, bool) {
	for _, pair := range pairs {
		if strings.EqualFold(pair.Name, name) {
			return pair.Value, true
		}
	}

	return "", false
}

// percentEncode encodes everything except RFC 3986 unreserved characters.
func percentEncode(value string) string {
	const hex = "0123456789ABCDEF"

	var builder strings.Builder

	for index := range len(value) {
		character := value[index]
		if isUnreserved(character) {
			builder.WriteByte(character)

			continue
		}

		builder.WriteByte('%')
		builder.WriteByte(hex[character>>4])
		builder.WriteByte(hex[character&0x0f])
	}

	return builder.String()
}

func isUnreserved(character byte) bool {
	switch {
	case character >= 'a' && character <= 'z',
		character >= 'A' && character <= 'Z',
		character >= '0' && character <= '9':
		return true
	default:
		return character == '-' || character == '.' || character == '_' || character == '~'
	}
}

// Transport sends requests and returns responses, whatever the status code.
//
// Implementations return an error only when no response was received; the
// client treats every error as a transport failure and may retry it. Non-2xx
// statuses are returned as ordinary responses. Implementations must not
// follow redirects themselves.
type Transport interface {
	// Do performs the request.
	Do(ctx context.Context, req *Request) (*Response, error)
}

// httpTransport is the default Transport backed by net/http.
type httpTransport struct {
	client  *http.Client
	timeout time.Duration
}

func newHTTPTransport(config Config) (*httpTransport, error) {
	base, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, newConfigError("unexpected default HTTP transport")
	}

	transport := base.Clone()
	if config.ProxyURL != "" {
		proxy, err := url.Parse(config.ProxyURL)
		if err != nil {
			return nil, newConfigError(fmt.Sprintf("proxy_url must be a valid URL: %v", err))
		}

		transport.Proxy = http.ProxyURL(proxy)
	}

	return &httpTransport{
		client: &http.Client{
			Transport: transport,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		timeout: config.RequestTimeout,
	}, nil
}

// Do implements Transport.
func (t *httpTransport) Do(ctx context.Context, req *Request) (*Response, error) {
	ctx, cancel := context.WithTimeout(ctx, t.timeout)
	defer cancel()

	httpRequest, err := http.NewRequestWithContext(ctx, http.MethodGet, req.URL(), http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("building request: %w", err)
	}

	for _, header := range req.Headers {
		httpRequest.Header.Add(header.Name, header.Value)
	}

	httpResponse, err := t.client.Do(httpRequest)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}

	defer func() { _ = httpResponse.Body.Close() }()

	body, err := io.ReadAll(httpResponse.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	response := &Response{Status: httpResponse.StatusCode, Body: string(body)}

	for name, values := range httpResponse.Header {
		for _, value := range values {
			response.Headers = append(response.Headers, Pair{Name: name, Value: value})
		}
	}

	return response, nil
}
