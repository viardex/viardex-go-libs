package httpclient_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/viardex/viardex-go-libs/httpclient"
)

func TestClient_PostAndGetJSON(t *testing.T) {
	t.Parallel()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodPost {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"created","count":42}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer ts.Close()

	client := httpclient.New(httpclient.Config{
		Timeout:       2 * time.Second,
		MaxRetries:    1,
		RetryWaitTime: 50 * time.Millisecond,
	})

	var postResp struct {
		Status string `json:"status"`
		Count  int    `json:"count"`
	}
	resp, err := client.PostJSON(context.Background(), ts.URL, map[string]string{"foo": "bar"}, &postResp, nil)
	if err != nil {
		t.Fatalf("unexpected error on PostJSON: %v", err)
	}
	if resp.StatusCode != http.StatusOK || postResp.Count != 42 {
		t.Errorf("expected count 42, got %+v", postResp)
	}

	var getResp struct {
		Status string `json:"status"`
	}
	resp, err = client.GetJSON(context.Background(), ts.URL, &getResp, nil)
	if err != nil {
		t.Fatalf("unexpected error on GetJSON: %v", err)
	}
	if resp.StatusCode != http.StatusOK || getResp.Status != "ok" {
		t.Errorf("expected status ok, got %+v", getResp)
	}
}

func TestClient_DoesNotRetryMutatingRequests(t *testing.T) {
	t.Parallel()
	var attempts atomic.Int32
	var secondBody string

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts.Add(1)
		bodyBytes, _ := io.ReadAll(r.Body)
		secondBody = string(bodyBytes)
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"temporary"}`))
	}))
	defer ts.Close()

	client := httpclient.New(httpclient.Config{
		Timeout:       2 * time.Second,
		MaxRetries:    2,
		RetryWaitTime: 5 * time.Millisecond,
	})

	var res struct {
		Status string `json:"status"`
	}
	resp, err := client.PostJSON(context.Background(), ts.URL, map[string]string{"foo": "bar"}, &res, nil)
	if err != nil {
		t.Fatalf("unexpected transport error: %v", err)
	}
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("expected original 503, got %d", resp.StatusCode)
	}
	if attempts.Load() != 1 {
		t.Fatalf("expected one attempt for POST, got %d", attempts.Load())
	}
	if secondBody != `{"foo":"bar"}` {
		t.Fatalf("unexpected request body: %q", secondBody)
	}
}

func TestClient_RetriesGetWithFullJitterBackoff(t *testing.T) {
	t.Parallel()
	var attempts atomic.Int32
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	}))
	defer ts.Close()

	client := httpclient.New(httpclient.Config{
		Timeout:       2 * time.Second,
		MaxRetries:    1,
		RetryWaitTime: time.Millisecond,
		RetryWaitMax:  2 * time.Millisecond,
	})
	var result struct {
		Status string `json:"status"`
	}
	resp, err := client.GetJSON(context.Background(), ts.URL, &result, nil)
	if err != nil {
		t.Fatalf("GetJSON retry failed: %v", err)
	}
	if resp.StatusCode != http.StatusOK || result.Status != "ok" || attempts.Load() != 2 {
		t.Fatalf("expected successful retry, got status=%d result=%+v attempts=%d", resp.StatusCode, result, attempts.Load())
	}
}
