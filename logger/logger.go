// Package logger configures structured slog logging with OpenTelemetry trace/span correlation.
package logger

import (
	"context"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/lmittmann/tint"
	"github.com/mattn/go-isatty"
	"go.opentelemetry.io/otel/trace"
)

type contextKey string

const (
	requestIDKey    contextKey = "pkg_request_id"
	traceIDKey      contextKey = "pkg_trace_id"
	userIDKey       contextKey = "pkg_user_id"
	actorContextKey contextKey = "pkg_actor_context"
)

var sensitiveKeys = map[string]struct{}{
	"password":      {},
	"passcode":      {},
	"pin":           {},
	"token":         {},
	"secret":        {},
	"cvv":           {},
	"pan":           {},
	"card_number":   {},
	"private_key":   {},
	"authorization": {},
}

type Config struct {
	Environment string
	Level       string
	Format      string
	Output      io.Writer
	AddSource   bool
	NoColor     bool
}

type contextHandler struct {
	next slog.Handler
}

func (h contextHandler) Enabled(ctx context.Context, level slog.Level) bool {
	return h.next.Enabled(ctx, level)
}

func (h contextHandler) Handle(ctx context.Context, r slog.Record) error {
	if ctx != nil {
		if reqID := RequestIDFromContext(ctx); reqID != "" {
			r.AddAttrs(slog.String("request_id", reqID))
		}
		if traceID := TraceIDFromContext(ctx); traceID != "" {
			r.AddAttrs(slog.String("trace_id", traceID))
		}
		if uID := UserIDFromContext(ctx); uID != "" {
			r.AddAttrs(slog.String("user_id", uID))
		}
	}
	return h.next.Handle(ctx, r)
}

func (h contextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return contextHandler{next: h.next.WithAttrs(attrs)}
}

func (h contextHandler) WithGroup(name string) slog.Handler {
	return contextHandler{next: h.next.WithGroup(name)}
}

func sanitizeAttr(_ []string, a slog.Attr) slog.Attr {
	keyLower := strings.ToLower(a.Key)
	if _, sensitive := sensitiveKeys[keyLower]; sensitive {
		return slog.String(a.Key, "[REDACTED]")
	}
	for s := range sensitiveKeys {
		if strings.Contains(keyLower, s) {
			return slog.String(a.Key, "[REDACTED]")
		}
	}
	return a
}

func sanitizeTintAttr(groups []string, a slog.Attr) slog.Attr {
	a = sanitizeAttr(groups, a)
	if a.Value.Kind() == slog.KindAny {
		if err, ok := a.Value.Any().(error); ok {
			styled := tint.Err(err)
			styled.Key = a.Key
			return styled
		}
	}
	return a
}

func isProductionEnv(env string) bool {
	switch strings.ToLower(strings.TrimSpace(env)) {
	case "production", "prod", "staging":
		return true
	default:
		return false
	}
}

func shouldDisableColor(out io.Writer, forceNoColor bool) bool {
	if forceNoColor || os.Getenv("NO_COLOR") != "" {
		return true
	}
	if fc := strings.TrimSpace(os.Getenv("FORCE_COLOR")); fc != "" && fc != "0" && strings.ToLower(fc) != "false" {
		return false
	}
	f, ok := out.(*os.File)
	if !ok {
		return true
	}
	return !isatty.IsTerminal(f.Fd()) && !isatty.IsCygwinTerminal(f.Fd())
}

func resolveFormat(format, env string) string {
	switch strings.ToLower(strings.TrimSpace(format)) {
	case "json":
		return "json"
	case "text":
		return "text"
	case "pretty", "tint", "console":
		return "pretty"
	}
	if isProductionEnv(env) {
		return "json"
	}
	return "pretty"
}

func parseLevel(levelStr string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(levelStr)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}

func New(cfg Config) *slog.Logger {
	out := cfg.Output
	if out == nil {
		out = os.Stdout
	}

	level := parseLevel(cfg.Level)
	var handler slog.Handler
	switch resolveFormat(cfg.Format, cfg.Environment) {
	case "pretty":
		handler = tint.NewHandler(out, &tint.Options{
			Level:       level,
			AddSource:   cfg.AddSource,
			TimeFormat:  time.TimeOnly,
			NoColor:     shouldDisableColor(out, cfg.NoColor),
			ReplaceAttr: sanitizeTintAttr,
		})
	case "text":
		handler = slog.NewTextHandler(out, &slog.HandlerOptions{
			Level:       level,
			AddSource:   cfg.AddSource,
			ReplaceAttr: sanitizeAttr,
		})
	default:
		handler = slog.NewJSONHandler(out, &slog.HandlerOptions{
			Level:       level,
			AddSource:   cfg.AddSource,
			ReplaceAttr: sanitizeAttr,
		})
	}

	return slog.New(contextHandler{next: handler})
}

func NewFromEnv() *slog.Logger {
	return New(Config{
		Environment: os.Getenv("VIARDEX_ENV"),
		Level:       os.Getenv("LOG_LEVEL"),
		Format:      os.Getenv("LOG_FORMAT"),
	})
}

var (
	defaultLoggerOnce sync.Once
	defaultLogger     *slog.Logger
)

func Default() *slog.Logger {
	defaultLoggerOnce.Do(func() {
		defaultLogger = NewFromEnv()
	})
	return defaultLogger
}

func SetDefault(l *slog.Logger) {
	if l != nil {
		defaultLogger = l
		slog.SetDefault(l)
	}
}

func WithRequestID(ctx context.Context, reqID string) context.Context {
	return context.WithValue(ctx, requestIDKey, reqID)
}

func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(requestIDKey).(string); ok && v != "" {
		return v
	}
	if v, ok := ctx.Value("request_id").(string); ok && v != "" {
		return v
	}
	return ""
}

func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

func TraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(traceIDKey).(string); ok && v != "" {
		return v
	}
	if sc := trace.SpanFromContext(ctx).SpanContext(); sc.IsValid() {
		return sc.TraceID().String()
	}
	return ""
}

// ActorContext captures request/actor provenance for structured audit logging without creating package cycles.
type ActorContext struct {
	ActorID    string
	ActorType  string
	ActorEmail string
	ActorRole  string
	IPAddress  string
	UserAgent  string
	RequestID  string
}

func WithActorContext(ctx context.Context, ac ActorContext) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	existing, _ := ActorFromContext(ctx)
	if ac.ActorID != "" {
		existing.ActorID = ac.ActorID
	}
	if ac.ActorType != "" {
		existing.ActorType = ac.ActorType
	}
	if ac.ActorEmail != "" {
		existing.ActorEmail = ac.ActorEmail
	}
	if ac.ActorRole != "" {
		existing.ActorRole = ac.ActorRole
	}
	if ac.IPAddress != "" {
		existing.IPAddress = ac.IPAddress
	}
	if ac.UserAgent != "" {
		existing.UserAgent = ac.UserAgent
	}
	if ac.RequestID != "" {
		existing.RequestID = ac.RequestID
	}
	return context.WithValue(ctx, actorContextKey, existing)
}

func ActorFromContext(ctx context.Context) (ActorContext, bool) {
	if ctx == nil {
		return ActorContext{}, false
	}
	ac, ok := ctx.Value(actorContextKey).(ActorContext)
	if ac.RequestID == "" {
		if reqID := RequestIDFromContext(ctx); reqID != "" {
			ac.RequestID = reqID
			ok = true
		}
	}
	return ac, ok
}

func WithUserID(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, userIDKey, userID)
}

func UserIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	if v, ok := ctx.Value(userIDKey).(string); ok && v != "" {
		return v
	}
	return ""
}

func FormatDuration(d time.Duration) string {
	return d.String()
}
