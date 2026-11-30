// Package httpclient provides a resilient HTTP JSON client with retries, circuit breaking, and OpenTelemetry tracing.
package httpclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/viardex/viardex-go-libs/resilience"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var ErrIndeterminate = errors.New("provider mutation outcome is indeterminate")

type Config struct {
	Timeout       time.Duration
	MaxRetries    int
	RetryWaitTime time.Duration
	RetryWaitMax  time.Duration
	Headers       map[string]string
	Breaker       *resilience.CircuitBreaker
}

func DefaultConfig() Config {
	return Config{
		Timeout:       15 * time.Second,
		MaxRetries:    3,
		RetryWaitTime: 200 * time.Millisecond,
		RetryWaitMax:  5 * time.Second,
		Headers: map[string]string{
			"User-Agent": "Viardex-Core/1.0",
		},
	}
}

type Client struct {
	retryClient *retryablehttp.Client
	config      Config
}

func New(cfg Config) *Client {
	cfg = normalizeConfig(cfg)
	rc := resilience.NewRetryableHTTPClient(resilience.RetryConfig{
		Timeout: cfg.Timeout, MaxRetries: cfg.MaxRetries,
		WaitMin: cfg.RetryWaitTime, WaitMax: cfg.RetryWaitMax,
	})

	return &Client{retryClient: rc, config: cfg}
}

func normalizeConfig(cfg Config) Config {
	if cfg.Timeout <= 0 {
		cfg.Timeout = 15 * time.Second
	}
	if cfg.MaxRetries < 0 {
		cfg.MaxRetries = 0
	}
	if cfg.RetryWaitTime <= 0 {
		cfg.RetryWaitTime = 200 * time.Millisecond
	}
	if cfg.RetryWaitMax <= 0 {
		cfg.RetryWaitMax = 5 * time.Second
	}
	if cfg.Headers == nil {
		cfg.Headers = DefaultConfig().Headers
	}
	return cfg
}

func (c *Client) PostJSON(ctx context.Context, url string, reqBody, respBody any, headers map[string]string) (*http.Response, error) {
	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	resp, err := c.doJSON(ctx, http.MethodPost, url, data, respBody, headers, true)
	if err != nil {
		return resp, fmt.Errorf("%w: %w", ErrIndeterminate, err)
	}
	return resp, nil
}

func (c *Client) GetJSON(ctx context.Context, url string, respBody any, headers map[string]string) (*http.Response, error) {
	return c.doJSON(ctx, http.MethodGet, url, nil, respBody, headers, false)
}

func (c *Client) DoJSON(ctx context.Context, method, url string, reqBody, respBody any, headers map[string]string) (*http.Response, error) {
	if reqBody == nil {
		return c.doJSON(ctx, method, url, nil, respBody, headers, false)
	}
	data, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("marshal request: %w", err)
	}
	return c.doJSON(ctx, method, url, data, respBody, headers, true)
}

func (c *Client) doJSON(ctx context.Context, method, rawURL string, payload []byte, respBody any, headers map[string]string, isJSONBody bool) (*http.Response, error) {
	ctx, span := startHTTPClientSpan(ctx, method, rawURL)
	defer span.End()

	var body any
	if payload != nil {
		body = payload
	}
	req, err := resilience.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("create request: %w", err)
	}
	if isJSONBody {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range c.config.Headers {
		req.Header.Set(k, v)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))

	var resp *http.Response
	if c.config.Breaker != nil {
		err = c.config.Breaker.ExecuteVoid(func() error {
			var doErr error
			resp, doErr = c.retryClient.Do(req)
			if doErr == nil && resp != nil && resp.StatusCode >= http.StatusInternalServerError {
				_ = resp.Body.Close()
				return fmt.Errorf("upstream returned HTTP %d", resp.StatusCode)
			}
			return doErr
		})
	} else {
		resp, err = c.retryClient.Do(req)
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return nil, fmt.Errorf("http request failed: %w", err)
	}
	if resp != nil {
		span.SetAttributes(attribute.Int("http.response.status_code", resp.StatusCode))
		if resp.StatusCode >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, http.StatusText(resp.StatusCode))
		}
	}

	if respBody != nil && resp.Body != nil {
		defer func() { _ = resp.Body.Close() }()
		bodyBytes, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			span.RecordError(readErr)
			return resp, fmt.Errorf("read response body: %w", readErr)
		}
		if len(bodyBytes) > 0 {
			if unmarshalErr := json.Unmarshal(bodyBytes, respBody); unmarshalErr != nil {
				return resp, fmt.Errorf("unmarshal response body: %w", unmarshalErr)
			}
		}
	}

	return resp, nil
}

func startHTTPClientSpan(ctx context.Context, method, rawURL string) (context.Context, trace.Span) {
	if ctx == nil {
		ctx = context.Background()
	}
	host := rawURL
	if parsed, err := url.Parse(rawURL); err == nil && parsed.Host != "" {
		host = parsed.Host
	}
	return otel.Tracer("viardex-core/http-client").Start(ctx, "http.client "+method+" "+host,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(
			attribute.String("http.request.method", method),
			attribute.String("server.address", host),
		),
	)
}
