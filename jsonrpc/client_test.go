package jsonrpc_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/viardex/viardex-go-libs/jsonrpc"
)

func TestClient_CallAndPostEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		method, _ := body["method"].(string)

		switch method {
		case "ok_method":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  map[string]string{"status": "ready"},
			})
		case "null_method":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result":  nil,
			})
		case "rpc_error_method":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"error":   map[string]any{"code": -32602, "message": "invalid params"},
			})
		case "http_error_method":
			http.Error(w, "bad gateway", http.StatusBadGateway)
		case "bad_json_method":
			_, _ = w.Write([]byte("{not-json"))
		case "envelope_method":
			_ = json.NewEncoder(w).Encode(map[string]any{"result": map[string]int{"ledger": 77}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cli := &jsonrpc.Client{
		Endpoint:   srv.URL,
		HTTPClient: srv.Client(),
		Label:      "testchain",
	}
	ctx := context.Background()

	var okOut struct {
		Status string `json:"status"`
	}
	if err := cli.Call(ctx, "ok_method", nil, &okOut); err != nil || okOut.Status != "ready" {
		t.Fatalf("Call(ok_method) = (%+v, %v)", okOut, err)
	}

	nullTarget := "keep"
	if err := cli.Call(ctx, "null_method", []any{1}, &nullTarget); err != nil || nullTarget != "keep" {
		t.Fatalf("Call(null_method) = (%q, %v)", nullTarget, err)
	}

	err := cli.Call(ctx, "rpc_error_method", nil, &okOut)
	var rpcErr *jsonrpc.RPCError
	if !errors.As(err, &rpcErr) || rpcErr.Code != -32602 || rpcErr.Message != "invalid params" {
		t.Fatalf("expected *RPCError(-32602), got %v", err)
	}

	if err := cli.Call(ctx, "http_error_method", nil, &okOut); err == nil {
		t.Fatal("expected HTTP 502 error")
	}

	if err := cli.Call(ctx, "bad_json_method", nil, &okOut); err == nil {
		t.Fatal("expected JSON decode error")
	}

	var envOut struct {
		Result struct {
			Ledger int `json:"ledger"`
		} `json:"result"`
	}
	if err := cli.PostEnvelope(ctx, "envelope_method", map[string]any{"method": "envelope_method"}, &envOut); err != nil || envOut.Result.Ledger != 77 {
		t.Fatalf("PostEnvelope = (%+v, %v)", envOut, err)
	}
}
