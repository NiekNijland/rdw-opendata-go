package rdw_test

import (
	"errors"
	"testing"
	"time"

	rdw "github.com/NiekNijland/rdw-opendata-go"
)

func TestDefaultsMatchDocumentedConstants(t *testing.T) {
	t.Parallel()

	config := rdw.DefaultConfig()

	assertEqual(t, config.AppToken, "")
	assertEqual(t, config.BaseURL, rdw.DefaultBaseURL)
	assertEqual(t, config.UserAgent, rdw.DefaultUserAgent)
	assertEqual(t, config.RequestTimeout, rdw.DefaultRequestTimeout)
}

func TestAcceptsOverrides(t *testing.T) {
	t.Parallel()

	client, err := rdw.New(
		rdw.WithAppToken("token-123"),
		rdw.WithBaseURL("https://example.test"),
		rdw.WithUserAgent("agent/1.0"),
		rdw.WithRequestTimeout(2500*time.Millisecond),
	)
	if err != nil {
		t.Fatal(err)
	}

	config := client.Config()
	assertEqual(t, config.AppToken, "token-123")
	assertEqual(t, config.BaseURL, "https://example.test")
	assertEqual(t, config.UserAgent, "agent/1.0")
	assertEqual(t, config.RequestTimeout, 2500*time.Millisecond)
}

func TestDefaultsAreBackwardCompatible(t *testing.T) {
	t.Parallel()

	config := rdw.DefaultConfig()

	assertEqual(t, config.MaxRetries, 0)
	assertEqual(t, config.RetryDelay, 200*time.Millisecond)
	assertEqual(t, len(config.DefaultHeaders), 0)
	assertEqual(t, config.RequestDelay, time.Duration(0))
	assertEqual(t, config.RequestDelayJitter, time.Duration(0))
	assertEqual(t, config.MaxRequestsPerWindow, uint64(0))
	assertEqual(t, config.ProxyURL, "")
}

func TestOptionsAreStoredOnTheConfig(t *testing.T) {
	t.Parallel()

	headers := map[string]string{"X-Extra": "yes"}

	client, err := rdw.New(
		rdw.WithMaxRetries(2),
		rdw.WithRetryDelay(time.Second),
		rdw.WithRequestDelay(500*time.Millisecond),
		rdw.WithRequestDelayJitter(250*time.Millisecond),
		rdw.WithMaxRequestsPerWindow(100),
		rdw.WithProxyURL("socks5://127.0.0.1:9050"),
		rdw.WithDefaultHeaders(headers),
	)
	if err != nil {
		t.Fatal(err)
	}

	headers["X-Extra"] = "changed"
	config := client.Config()

	assertEqual(t, config.MaxRetries, 2)
	assertEqual(t, config.RetryDelay, time.Second)
	assertEqual(t, config.RequestDelay, 500*time.Millisecond)
	assertEqual(t, config.RequestDelayJitter, 250*time.Millisecond)
	assertEqual(t, config.MaxRequestsPerWindow, uint64(100))
	assertEqual(t, config.ProxyURL, "socks5://127.0.0.1:9050")
	assertEqual(t, config.DefaultHeaders["X-Extra"], "yes")
}

func TestInvalidOptionsAreRejected(t *testing.T) {
	t.Parallel()

	tests := map[string]rdw.Option{
		"zero timeout":      rdw.WithRequestTimeout(0),
		"negative timeout":  rdw.WithRequestTimeout(-time.Second),
		"negative retries":  rdw.WithMaxRetries(-1),
		"negative delay":    rdw.WithRetryDelay(-time.Second),
		"negative request":  rdw.WithRequestDelay(-time.Second),
		"negative jitter":   rdw.WithRequestDelayJitter(-time.Second),
		"proxy without url": rdw.WithProxyURL("not a url"),
		"proxy scheme":      rdw.WithProxyURL("ftp://proxy.test"),
		"proxy host":        rdw.WithProxyURL("http://"),
		"proxy unparsable":  rdw.WithProxyURL("http://[::1"),
	}

	for name, option := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			_, err := rdw.New(option)
			if !errors.Is(err, rdw.ErrInvalidConfig) || !errors.Is(err, rdw.ErrClient) {
				t.Fatalf("New error = %v, want invalid config client error", err)
			}

			_, err = rdw.NewSocrataClient(option)
			if !errors.Is(err, rdw.ErrInvalidConfig) {
				t.Fatalf("NewSocrataClient error = %v", err)
			}
		})
	}
}

func TestValidSocksProxyIsAccepted(t *testing.T) {
	t.Parallel()

	if _, err := rdw.New(rdw.WithProxyURL("socks5://127.0.0.1:9050")); err != nil {
		t.Fatal(err)
	}
}
