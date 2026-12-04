# adder

A small HTTP API that accepts a list of numbers and returns their sum.

```bash
curl -s -X POST localhost:8080/add -d '{"numbers": [1, 2, 3.5]}'
# {"result":6.5}
```

The full contract is in [`api/openapi.yaml`](api/openapi.yaml) (OpenAPI 3.0).

| Case | Status |
|---|---|
| Success | `200` `{"result": <number>}` |
| Malformed JSON, unknown fields, or empty `numbers` | `400` `{"error": "..."}` |
| Sum overflows a 64-bit float | `422` `{"error": "..."}` |
| Non-POST method | `405` |

## Setting up the local environment

Requires Go 1.26+ and Make.

```bash
./scripts/setup-local.sh
```

This creates `.env` from `.env.example` (never overwriting an existing one) and downloads modules. The app has no external dependencies; if one is added, define it in `compose.yaml` and the script will start it with Docker Compose.

## Testing locally

```bash
./scripts/test-local.sh
```

Runs `make test`, which writes coverage to `artifacts/coverage.out` and `artifacts/coverage.html`.

## Running the app locally

```bash
./scripts/run-local.sh
```

Listens on `PORT` from `.env` (default `8080`).

## Make targets

| Target | What it does |
|---|---|
| `make build` | Builds `bin/adder`, then runs tests with coverage |
| `make test` / `make coverage` | Runs all tests, prints coverage, writes `artifacts/coverage.{out,html}` |
| `make run` | Runs the server with `go run` |
| `make openapi-lint` | Validates `api/openapi.yaml` |
| `make clean` | Removes `artifacts/` and `bin/` |

## Architecture

```text
cmd/server/             composition root: wiring, config, graceful shutdown
internal/
  apperrors/            shared sentinel errors (ErrInvalidInput, ErrOutOfRange)
  domain/sum_model.go   Sum model: validates operands, computes the total
  service/              SumService orchestrates the use case
  httpapi/
    dto/                AddRequest, AddResponse, ErrorResponse (the HTTP contract)
    handler/            thin handler: decode, call service, map errors to status codes
    routes.go           route registration
api/openapi.yaml        API contract
```

Dependencies point inward: `httpapi` → `service` → `domain` → `apperrors`.

- **Models own the rules.** `Sum` rejects empty or non-finite input and detects overflow.
- **Services orchestrate.** No HTTP or business rules in `SumService`.
- **Handlers are dumb.** They translate HTTP ⇄ DTOs and map errors with `errors.Is`.
- **Errors bubble up**, wrapped with `%w`, and are mapped to a status only at the HTTP boundary.

There is no repository layer because nothing is persisted. Add one (`*_repository.go`) if that changes.
