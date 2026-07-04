# template-cleanarch-go-v1

Clean-architecture Go service template. One example module (`product`,
plain CRUD) demonstrates the pattern end to end — copy `internal/modules/product`
as the starting point for a new module.

This template evolved from a CRUD-heavy layered template (entity → repository
→ service → delivery, each split into public interface + `internal/` impl).
That pattern is kept — it's a good, readable convention — but five gaps were
fixed:

## What changed vs. a plain layered template

1. **The use case (service) owns the persistence port, not the repository.**
   `internal/modules/product/service/service.go` declares `type Repository
   interface {...}` — only the methods the use case actually calls. The
   postgres adapter (`internal/modules/product/repository/postgres`)
   implements it and asserts conformance with
   `var _ service.Repository = (*Repository)(nil)`. `service` does not import
   `postgres` at all — the dependency arrow points inward, toward the domain,
   not outward toward infrastructure. This is what actually makes the
   "swap the database" and "unit test without a DB" promises of clean
   architecture true, rather than just aspirational.

2. **Cross-module reads go through `Service`, never `Repository`.**
   `product.NewModule` returns `service.Service` (see
   `internal/modules/product/product.go`). The `order` module needs product
   data, so `order.NewModule` takes a `product/service.Service` as a
   constructor argument (wired in `cmd/api/internal/config/config.go`) —
   never `product/repository/postgres.Repository` and never the port
   interface directly. `internal/modules/order/service/service.go` imports
   only `product/service`, so `order`'s business rules can't bypass
   `product`'s (soft-delete filtering, future authorization, etc.) — this
   isn't just a convention, it's the only import path the compiler allows.

3. **Domain validation lives in `entity`/`service`, never in the HTTP
   handler.** `entity.NewProduct`, `entity.NewProductName`, `entity.NewPrice`
   enforce invariants; `service.Create`/`Update` call them.
   `delivery/http/handler.go` only binds and shapes JSON — it never
   constructs or validates a domain value itself. A worker or gRPC handler
   added later gets the same guarantees for free.

4. **The port pattern is actually exercised by a test — at both layers.**
   `internal/modules/product/service/service_test.go` uses a hand-rolled
   `fakeRepository` (no mockgen, no database, no docker) to test validation
   and business-rule branches in isolation. This is the payoff of point 1 —
   if you can't unit test the service without spinning up postgres, the
   "clean" in clean architecture isn't real yet.
   `internal/modules/order/service/service_test.go` does the same for the
   *cross-module* port from point 2: it fakes `product/service.Service`
   directly (no fake database needed either), proving `order` never needs a
   real `product` or a real database to test its own business rules.
   Separately, `internal/modules/product/repository/postgres/repository_integration_test.go`
   (build tag `integration`, run via `make test-integration`) spins up a real
   Postgres with testcontainers-go to cover the gorm query logic itself
   (`ILIKE` search, soft-delete filtering, `RowsAffected` checks) that a fake
   repository can't exercise. `make test` / plain `go test ./...` skips it,
   so CI without Docker still passes.

5. **Config fails fast.** `cmd/api/internal/env/env.go`'s `Load()` returns an
   error listing every missing required env var (e.g. `DATABASE_DSN`) so the
   process refuses to start instead of failing on the first request.

## Layout

```
cmd/api/                          composition root: env, config wiring, main.go
  internal/env/                   typed env struct + Load() with fail-fast validation
  internal/config/                builds db/logger/engine, calls each module's NewModule

internal/pkg/                     cross-cutting infra, no business logic
  errors/                         AppError + codes.Code -> HTTP status mapping
  response/                       response.New(ctx, data, err) — the only place that writes to gin.Context
  httpx/                          gin.Engine builder (mode, trusted proxies, 404/405 shape)
  logger/                         zap logger
  database/                       gorm/postgres connection + pool config

internal/modules/product/         one module = one bounded business capability
  entity/                         pure domain model + value objects + invariants (zero framework deps)
  service/                        use case: declares Repository port + Service port, implements Service
  service/service_test.go         unit tests against a fake Repository, no DB needed
  repository/postgres/            adapter implementing service.Repository via gorm
  repository/postgres/*_integration_test.go   real-Postgres tests, build tag `integration`
  delivery/http/                  gin handlers: bind -> call service -> response.New
  product.go                      module composition root: wires repo -> service -> routes

internal/modules/order/           second module: demonstrates a cross-module read
  service/service.go              depends on product/service.Service (port), not product's repository
  service/service_test.go         unit tests fake both its own Repository and product/service.Service
  order.go                        composition root: NewModule(router, db, products product/service.Service)
```

## Adding a new module

1. Copy `internal/modules/product` to `internal/modules/<name>`, rename the
   package and the value objects/entity fields.
2. Define `Repository` (port) and `Service` (port) in `service/service.go` —
   only the methods this use case needs.
3. Implement the port in `repository/<adapter>/`, with the `var _
   service.Repository = (*Repository)(nil)` assertion.
4. Put every invariant in `entity/`, call it from `service/`, never from
   `delivery/http/`.
5. Wire it in `<name>.go`'s `NewModule`, then call that from
   `cmd/api/internal/config/config.go`.
6. If another module needs this one, pass its `service.Service` in as a
   constructor argument — do not import its `repository` package.

## Commands

```bash
cp .env.example .env   # then edit DATABASE_DSN
make run               # go run ./cmd/api
make test              # go test ./... -cover
make test-integration  # go test -tags=integration ./... -cover (needs Docker)
make lint              # go vet ./...
make build             # binary at bin/api
```

## Deliberately out of scope for this template

- Auth/JWT, rate limiting, CORS, tracing/APM — add these as `httpx.EngineOption`
  functions (see the gin `Use` pattern) once the project needs them; they're
  orthogonal to the clean-arch layering shown here.
- A DI container (wire/fx) — manual wiring in `config.go` is preferred while
  the module count is small; introduce one only if wiring genuinely gets
  unwieldy.
- Cross-module transactions (unit-of-work) — if a use case ever needs to
  write across two modules atomically, that needs an explicit decision
  (shared `*gorm.DB` transaction passed down, or an outbox/saga), not a
  silent convention.
