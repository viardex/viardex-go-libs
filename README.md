# viardex-go-libs

Shared, domain-agnostic Go utility packages used across Viardex backend services (`viardex-core`, `viardex-aml`, etc.).

## Packages

- `apperr` — Structured HTTP/application error types and constructors
- `cache` — Bounded expirable LRU + TTL singleflight loaders (`KeyedTTLLoader`, `TTLLoader`)
- `country` — ISO-3166 alpha-2 and special region code display-name lookup and normalization
- `csvexport` — CSV rendering with spreadsheet formula-injection neutralization
- `env` — Typed environment variable loading and `.env` parsing helpers
- `httpclient` — Resilient HTTP client with retry, circuit breaker, and OpenTelemetry tracing
- `idgen` — ULID, UUID, and prefixed reference generators
- `jsonrpc` — Lightweight JSON-RPC 2.0 client helpers
- `jwtauth` — JWT claims, signing, verification, and error definitions
- `logger` — Structured `slog` initialization with OpenTelemetry trace/span correlation
- `pagination` — Cursor, offset, and page/limit pagination helpers (`Params`, `Meta`, `Result`)
- `pgconv` — `pgx/pgtype` <-> Go primitive, UUID, numeric, and `shopspring/decimal` conversions
- `phone` — E.164 phone number normalization and dial-code formatting
- `redislock` — Redis-backed distributed mutexes with owner-verified extend and release
- `registry` — Thread-safe typed provider registry
- `resilience` — Exponential backoff, retry loops, and circuit breaker wrappers
- `response` — Standard Echo JSON response envelope helpers (`APIResponse`, `APIErrorResponse`)
- `security` — AES encryption, Argon2/bcrypt hashing, HMAC verification, and recovery codes
- `strutil` — Generic string fallback, rune-safe truncation, and digit checks

## Usage

Install in a service repository:

```bash
go get github.com/viardex/viardex-go-libs@v0.2.0
```

Because this repository is public, `go mod download` resolves directly through `proxy.golang.org` with no extra `Dockerfile`, `GOPRIVATE`, or token setup required.

## Developing Alongside Services

When iterating on `viardex-go-libs` and `viardex-core` (or `viardex-aml`) side-by-side locally, use a temporary Go workspace (`go work init ./viardex-core ./viardex-go-libs`, untracked in git) instead of committing local `replace` directives to `go.mod`.
