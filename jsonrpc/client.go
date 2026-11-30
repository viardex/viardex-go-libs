// Package jsonrpc provides a lightweight JSON-RPC 2.0 HTTP client.
package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const defaultMaxBodyBytes int64 = 4 << 20

// RPCError represents an error returned inside a JSON-RPC 2.0 response envelope.
type RPCError struct {
	Label   string
	Method  string
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *RPCError) Error() string {
	prefix := strings.TrimSpace(e.Label)
	if prefix == "" {
		prefix = "jsonrpc"
	}
	return fmt.Sprintf("%s: rpc %s error %d: %s", prefix, e.Method, e.Code, e.Message)
}

// Client is a lightweight JSON-RPC HTTP transport helper.
type Client struct {
	Endpoint     string
	HTTPClient   *http.Client
	MaxBodyBytes int64
	Label        string
}

type requestEnvelope struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params"`
}

type responseEnvelope struct {
	Result json.RawMessage `json:"result"`
	Error  *RPCError       `json:"error,omitempty"`
}

// Call executes a JSON-RPC 2.0 request and unmarshals non-null results into dest.
func (c *Client) Call(ctx context.Context, method string, params any, dest any) error {
	if params == nil {
		params = []any{}
	}
	body, err := c.postJSON(ctx, "rpc "+method, requestEnvelope{
		JSONRPC: "2.0",
		ID:      1,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return err
	}
	var env responseEnvelope
	if err := json.Unmarshal(body, &env); err != nil {
		return fmt.Errorf("%s: decode rpc %s response: %w", c.label(), method, err)
	}
	if env.Error != nil {
		env.Error.Label = c.label()
		env.Error.Method = method
		return env.Error
	}
	if dest == nil || len(env.Result) == 0 || string(env.Result) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Result, dest); err != nil {
		return fmt.Errorf("%s: decode rpc %s result: %w", c.label(), method, err)
	}
	return nil
}

// PostEnvelope sends an arbitrary JSON POST payload and unmarshals the JSON response into respDest.
func (c *Client) PostEnvelope(ctx context.Context, labelOp string, reqPayload any, respDest any) error {
	body, err := c.postJSON(ctx, labelOp, reqPayload)
	if err != nil {
		return err
	}
	if respDest == nil {
		return nil
	}
	if err := json.Unmarshal(body, respDest); err != nil {
		return fmt.Errorf("%s: decode %s response: %w", c.label(), labelOp, err)
	}
	return nil
}

func (c *Client) postJSON(ctx context.Context, labelOp string, reqPayload any) ([]byte, error) {
	payload, err := json.Marshal(reqPayload)
	if err != nil {
		return nil, fmt.Errorf("%s: marshal %s: %w", c.label(), labelOp, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("%s: build %s request: %w", c.label(), labelOp, err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("%s: %s: %w", c.label(), labelOp, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, c.maxBodyBytes()))
	if err != nil {
		return nil, fmt.Errorf("%s: read %s response: %w", c.label(), labelOp, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s: %s http %d: %s", c.label(), labelOp, resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return body, nil
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 15 * time.Second}
}

func (c *Client) maxBodyBytes() int64 {
	if c.MaxBodyBytes > 0 {
		return c.MaxBodyBytes
	}
	return defaultMaxBodyBytes
}

func (c *Client) label() string {
	if clean := strings.TrimSpace(c.Label); clean != "" {
		return clean
	}
	return "jsonrpc"
}
