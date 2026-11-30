package logger_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/viardex/viardex-go-libs/logger"
)

func TestLogger_JSONFormattingAndContext(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
		Output: buf,
	})

	ctx := context.Background()
	ctx = logger.WithRequestID(ctx, "req-12345")
	ctx = logger.WithTraceID(ctx, "trace-abcde")
	ctx = logger.WithUserID(ctx, "user-67890")

	l.InfoContext(ctx, "test event", "action", "transfer")

	var entry map[string]any
	err := json.Unmarshal(buf.Bytes(), &entry)
	require.NoError(t, err)

	assert.Equal(t, "test event", entry["msg"])
	assert.Equal(t, "transfer", entry["action"])
	assert.Equal(t, "req-12345", entry["request_id"])
	assert.Equal(t, "trace-abcde", entry["trace_id"])
	assert.Equal(t, "user-67890", entry["user_id"])
}

func TestLogger_Redaction(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New(logger.Config{
		Level:  "info",
		Format: "json",
		Output: buf,
	})

	l.Info("sensitive data test",
		"password", "secret123",
		"pin", "9999",
		"user_token", "jwt.token.here",
		"safe_field", "visible_value",
	)

	var entry map[string]any
	err := json.Unmarshal(buf.Bytes(), &entry)
	require.NoError(t, err)

	assert.Equal(t, "[REDACTED]", entry["password"])
	assert.Equal(t, "[REDACTED]", entry["pin"])
	assert.Equal(t, "[REDACTED]", entry["user_token"])
	assert.Equal(t, "visible_value", entry["safe_field"])
}

func TestLogger_TextFormat(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New(logger.Config{
		Level:  "debug",
		Format: "text",
		Output: buf,
	})

	l.Debug("debug message", "key", "val")
	assert.Contains(t, buf.String(), "debug message")
	assert.Contains(t, buf.String(), "key=val")
}

func TestLogger_DevelopmentDefaultsToTintPretty(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New(logger.Config{
		Environment: "development",
		Level:       "info",
		Output:      buf,
		NoColor:     true,
	})

	l.Error("request failed",
		slog.String("password", "supersecret"),
		slog.Any("error", errors.New("upstream timeout")),
	)

	out := buf.String()
	assert.Contains(t, out, "ERR")
	assert.Contains(t, out, "request failed")
	assert.Contains(t, out, "password=[REDACTED]")
	assert.Contains(t, out, `error="upstream timeout"`)
	assert.False(t, json.Valid(buf.Bytes()), "development logger should use tint pretty output, not JSON")
}

func TestLogger_ProductionDefaultsToJSON(t *testing.T) {
	buf := &bytes.Buffer{}
	l := logger.New(logger.Config{
		Environment: "production",
		Level:       "info",
		Output:      buf,
	})

	l.Info("server listening", slog.String("addr", ":3000"))

	var entry map[string]any
	require.NoError(t, json.Unmarshal(buf.Bytes(), &entry))
	assert.Equal(t, "INFO", entry["level"])
	assert.Equal(t, "server listening", entry["msg"])
	assert.Equal(t, ":3000", entry["addr"])
}
