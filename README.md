# Link Shortener

A config-driven URL shortener in Go, designed for deployment on AWS (e.g. EC2). Uses dependency injection for store and cache so you can swap SQLite for Postgres/Mongo and in-memory cache for Redis by adding new adapters.

## Features

- **Redirect**: `GET /<shortURL>` — returns 302 to long URL
- **Create**: `PUT /new` — body `{"long_url":"...", "short":"..."}` (optional custom short ≥ `MIN_CUSTOM_SHORT_LENGTH`, default 5). Auth required.
- **Kill switch**: `PUT /kill` — toggle to disable all APIs except `/kill`. Auth required.

Config-driven: endpoints and rate limits can be enabled/disabled and tuned via env vars. Rate limiting is global per-endpoint (no per-IP state). Reserved words (e.g. about, exit, admin) are blocked for custom shorts.

## Quick start

```bash
# Set JWT signing secret (shared by server and gen-token)
export AUTH_TOKEN=your-secret

# Run server (creates ./data for DB)
go run ./cmd/server
```

In another terminal, generate a JWT and call protected APIs:

```bash
export AUTH_TOKEN=your-secret   # same as server
export JWT=$(go run ./cmd/gen-token)

# Create a link
curl -X PUT http://localhost:8080/new \
  -H "Authorization: Bearer $JWT" \
  -H "Content-Type: application/json" \
  -d '{"long_url":"https://example.com"}'

# Redirect (no auth)
curl -I http://localhost:8080/<shortURL>

# Kill switch
curl -X PUT http://localhost:8080/kill -H "Authorization: Bearer $JWT"
```

Config is a singleton: call `config.Load()` once (e.g. in main), then any component can `config.Get()` to read it. Config is structured in sub-structs with `envPrefix` (see [caarlos0/env](https://github.com/caarlos0/env)). Use `env.sample`; run `make setup-config` to copy to `.env`.

## Configuration (env)

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | 8080 | Server port |
| `STORE_DB_PATH` | ./data/links.db | SQLite path |
| `AUTH_TOKEN` | (required) | JWT signing secret; use with `gen-token` to produce Bearer JWTs |
| `CACHE_UPPER_BOUND` | 10000 | LFU cache evicts when size exceeds this (entry count) |
| `CACHE_LOWER_BOUND` | 8000 | LFU evicts down to this many entries |
| `ENDPOINTS_REDIRECT_ENABLED` | true | Enable GET redirect |
| `ENDPOINTS_CREATE_ENABLED` | true | Enable PUT /new |
| `ENDPOINTS_KILL_SWITCH_ENABLED` | true | Enable PUT /kill |
| `KILL_SWITCH_ON` | false | Initial kill switch state |
| `RATE_LIMIT_GLOBAL_RPM` | 1000 | Global requests per minute |
| `RATE_LIMIT_GLOBAL_BURST` | 1000 | Global token bucket burst |
| `RATE_LIMIT_REDIRECT_RPM` | 120 | Redirect endpoint RPM |
| `RATE_LIMIT_REDIRECT_BURST` | 120 | Redirect endpoint burst |
| `RATE_LIMIT_CREATE_RPM` | 30 | Create endpoint RPM |
| `RATE_LIMIT_CREATE_BURST` | 30 | Create endpoint burst |
| `RATE_LIMIT_KILL_SWITCH_RPM` | 5 | Kill endpoint RPM |
| `RATE_LIMIT_KILL_SWITCH_BURST` | 5 | Kill endpoint burst |
| `S3_BACKUP_ENABLED` | false | Enable SQLite backup to S3 |
| `S3_BACKUP_CRON_EXPR` | 0 */6 * * * | Cron for backup (every 6h) |
| `S3_BACKUP_BUCKET` | | S3 bucket name |
| `S3_BACKUP_KEY_PREFIX` | backups/ | S3 key prefix |
| `SHORTENER_MIN_CUSTOM_SHORT_LENGTH` | 5 | Min length for custom short in PUT /new |
| `SHORTENER_RANDOM_SHORT_LENGTH` | 6 | Length of auto-generated random short URL |
| `SHORTENER_BLOCKED_WORDS` | about,exit,... | Comma-separated reserved words for custom shorts |

## Database schema (SQLite)

The default store uses a single table `links`:

| Column       | Type    | Description                                      |
|-------------|---------|--------------------------------------------------|
| `id`        | TEXT PK | UUID v4                                          |
| `short_url` | TEXT    | Unique index; the short path                     |
| `long_url`  | TEXT    | Target URL                                       |
| `created_at`| TEXT    | ISO8601 (e.g. RFC3339)                           |
| `blocked`   | INTEGER | 0/1; when 1, `Get` returns not found             |
| `block_reason` | TEXT | Reason when blocked (optional)                   |
| `created_by`| TEXT    | Set from JWT `sub` when creating the link        |

Queries are defined as constants in `internal/store/sqlite/queries.go`.

## Docker (EC2)

```bash
docker build -t linkshortner .
docker run -p 8080:8080 -e AUTH_TOKEN=your-token -v /app/data:/app/data linkshortner
```

Persist data by mounting a volume at `/app/data`. For S3 backup, set `S3_BACKUP_ENABLED=true`, `S3_BACKUP_BUCKET`, and ensure the container has AWS credentials (env or IAM role).

## Project layout

- `cmd/server` — main HTTP server and DI wiring
- `cmd/gen-token` — generate a JWT (set `AUTH_TOKEN` to signing secret; output is the Bearer token)
- `internal/config` — env-based config
- `internal/store` — store interface; `store/sqlite` adapter
- `internal/cache` — cache interface; `cache/lfu` in-memory LFU
- `internal/middleware` — auth, rate limit, kill switch
- `internal/handler` — redirect, create, kill
- `internal/service` — shortener logic (resolve, create)
- `internal/cron` — S3 backup
- `pkg/base62` — base62 encoding and random string

## Adding adapters

- **Store**: implement `store.Store` (Get, Set, Exists, Close); wire in `cmd/server/main.go`.
- **Cache**: implement `cache.Cache` (Get, Set, Delete); wire in main.

## Postman

Import `postman_collection.json`. Set collection variable `token` to a JWT (run `go run ./cmd/gen-token` with `AUTH_TOKEN` set) and `baseUrl` to your server (e.g. `http://localhost:8080`).

## Makefile

- `make test` — run tests
- `make mocks` — generate mocks from interfaces (requires `go install go.uber.org/mock/mockgen@v0.4.0`)
- `make setup-config` — copy `env.sample` → `.env`
- `make run` — run server (sources `.env` if present)
- `make build` — build `server` and `gen-token` binaries

## Tests

```bash
go test ./...
# or
make test
```

Tests use gomock-generated mocks only (`mock_store`, `mock_cache`). Use `config.SetForTest(cfg)` and `defer restore()` to inject config in tests. Regenerate mocks with `make mocks`.
