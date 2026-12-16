# viardex-go-libs Engineering Rules

Public, domain-agnostic Go utility module (`github.com/viardex/viardex-go-libs`) shared across Viardex Go backend services (`viardex-api`, `viardex-aml`, etc.).

## Packages

- `apperr`, `cache`, `country`, `csvexport`, `env`, `httpclient`, `idgen`, `jsonrpc`, `jwtauth`, `logger`, `pagination`, `pgconv`, `phone`, `redislock`, `registry`, `resilience`, `response`, `security`, `strutil`

## Conventions

- **Domain Agnosticism:** Keep every package free of Viardex product/service-specific types, business rules, and environment assumptions.
- **Minimal Public Surface:** Export narrow, idiomatic Go APIs; never leave unused helpers or deprecated compatibility shims behind.
- **Error Handling & Formatting:** Format with `gofmt`, wrap returned errors with clear context, and keep comments concise (document non-obvious invariants, security/crypto contracts, or exported API semantics only).
- **Local Co-Development:** Never commit local `replace` directives in consumer `go.mod` files (`viardex-api`, `viardex-aml`); use an untracked local `go.work` workspace instead.
- **Public Module Caution:** This repository is public (resolved via `proxy.golang.org`) — never commit secrets, internal infrastructure endpoints, or proprietary credentials.

## Verification

```bash
gofmt -w .
go vet ./...
go test -race ./...
```
