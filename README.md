# viardex-go-libs

Shared, domain-agnostic Go utility packages used across Viardex backend services (`viardex-core`, `viardex-aml`, etc.).

## Packages

- `apperr` — Structured HTTP/application error types and constructors
- `cache` — Bounded expirable LRU + TTL singleflight loaders (`KeyedTTLLoader`, `TTLLoader`) and distributed locks
- `client` — Resilient HTTP client with retry and circuit breaker support
- `csvexport` — CSV rendering with spreadsheet formula-injection neutralization
- `env` — Typed environment variable loading and `.env` parsing helpers
- `idgen` — ULID, UUID, and prefixed reference generators
- `jsonrpc` — Lightweight JSON-RPC 2.0 client helpers
- `jwt` — JWT claims, signing, verification, and error definitions
- `logger` — Structured `slog` initialization with OpenTelemetry trace/span correlation
- `pagination` — Cursor and page/limit pagination helpers
- `pgconv` — `pgx/pgtype` <-> Go primitive, UUID, numeric, and `shopspring/decimal` conversions
- `registry` — Thread-safe typed provider registry
- `resilience` — Exponential backoff, retry loops, and circuit breaker wrappers
- `response` — Standard Echo JSON response envelope helpers
- `security` — AES encryption, Argon2/bcrypt hashing, HMAC verification, and recovery codes
- `strutil` — String, country normalization, phone formatting, and status mapping utilities

## Usage

Because this repository is private under `github.com/viardex/*`, configure `GOPRIVATE` locally:

```bash
go env -w GOPRIVATE=github.com/viardex/*
```

Install in a service repository:

```bash
go get github.com/viardex/viardex-go-libs@v0.1.0
```

## Docker / Railway Builds

Pass a read-only GitHub token (`GITHUB_TOKEN` with `Contents: Read` permission on `viardex/viardex-go-libs`) as a build argument / Railway variable, and configure `GOPRIVATE=github.com/viardex/*` with temporary `git config` rewrite during `go mod download`.

## Developing Alongside Services

When iterating on `viardex-go-libs` and `viardex-core` (or `viardex-aml`) side-by-side locally, use a temporary Go workspace (`go work init ./viardex-core ./viardex-go-libs`, untracked in git) instead of committing local `replace` directives to `go.mod`.
