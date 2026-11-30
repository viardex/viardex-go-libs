package resilience

import (
	"context"
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
)

// RetryConfig controls safe HTTP retries. Timeout caps each attempt while the
// request context controls the overall operation duration.
type RetryConfig struct {
	Timeout    time.Duration
	MaxRetries int
	WaitMin    time.Duration
	WaitMax    time.Duration
}

func NewRetryableHTTPClient(cfg RetryConfig) *retryablehttp.Client {
	cfg = normalizeRetryConfig(cfg)
	client := retryablehttp.NewClient()
	client.Logger = nil
	client.HTTPClient = &http.Client{Timeout: cfg.Timeout}
	client.RetryMax = cfg.MaxRetries
	client.RetryWaitMin = cfg.WaitMin
	client.RetryWaitMax = cfg.WaitMax
	client.ErrorHandler = retryablehttp.PassthroughErrorHandler
	client.Backoff = fullJitterBackoff
	client.CheckRetry = retryPolicy
	return client
}

type methodContextKey struct{}

func NewRequestWithContext(ctx context.Context, method, url string, body any) (*retryablehttp.Request, error) {
	request, err := retryablehttp.NewRequestWithContext(ctx, method, url, body)
	if err != nil {
		return nil, err
	}
	request.Request = request.Request.WithContext(context.WithValue(request.Context(), methodContextKey{}, method))
	return request, nil
}

func retryPolicy(ctx context.Context, resp *http.Response, err error) (bool, error) {
	method, _ := ctx.Value(methodContextKey{}).(string)
	if !isSafeMethod(method) {
		return false, nil
	}
	return retryablehttp.DefaultRetryPolicy(ctx, resp, err)
}

func isSafeMethod(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func normalizeRetryConfig(cfg RetryConfig) RetryConfig {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.WaitMin <= 0 {
		cfg.WaitMin = 200 * time.Millisecond
	}
	if cfg.WaitMax <= 0 {
		cfg.WaitMax = 5 * time.Second
	}
	return cfg
}
