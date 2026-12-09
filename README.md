# Gin CRUD Starter

A Go REST API built with Gin, PostgreSQL, GORM, and Redis. The starter provides paginated Product CRUD endpoints and caches individual Product reads in Redis.

## What is included

- Gin HTTP server with graceful shutdown.
- PostgreSQL persistence through GORM.
- Redis cache-aside for `GET /api/v1/products/:id`. A cache miss or Redis read error falls back to PostgreSQL. Cached items expire after `REDIS_CACHE_TTL`; Product updates and deletes remove the matching cache entry.
- `/health` endpoint that checks PostgreSQL and Redis connectivity.
- Docker Compose services for the API, PostgreSQL, and Redis.
- SQL schema migration in `internal/database/migrations/`.

The API currently has no authentication or authorization. Add access controls before exposing it outside a trusted development environment.

## Requirements

- Docker Desktop with Docker Compose, for the container setup.
- Go 1.26.4 or later, for running the API directly on your machine.
- `curl`, for the example requests.

## Configure the environment

Create a local environment file if you do not already have one:

```sh
[ -f .env ] || cp .env.example .env
```

This keeps an existing `.env` file intact. The example values are for local development; replace the passwords before using a shared or production environment. The `.env` file is ignored by Git.

| Variable | Default | Purpose |
| --- | --- | --- |
| `APP_PORT` | `8080` | Port used by the API process. |
| `APP_ENV` | `development` | Gin runs in release mode when this is not `development`. |
| `POSTGRES_HOST` | `localhost` | PostgreSQL hostname; Compose sets this to `postgres` for the API container. |
| `POSTGRES_PORT` | `5432` | PostgreSQL port. |
| `POSTGRES_USER` | `appuser` | PostgreSQL username. |
| `POSTGRES_PASSWORD` | `change-me` | PostgreSQL password. |
| `POSTGRES_DB` | `appdb` | PostgreSQL database name. |
| `POSTGRES_SSLMODE` | `disable` | PostgreSQL SSL mode. |
| `REDIS_ADDR` | `localhost:6379` | Redis address; Compose sets this to `redis:6379` for the API container. |
| `REDIS_PASSWORD` | `change-me` | Redis password. |
| `REDIS_DB` | `0` | Redis logical database number. |
| `REDIS_CACHE_TTL` | `5m` | Lifetime for cached Product details. Use a Go duration such as `30s` or `10m`. |
| `HOST_PORT` | `8080` | Host port mapped to the API container. |
| `POSTGRES_HOST_PORT` | `5432` | Host port mapped to PostgreSQL. |
| `REDIS_HOST_PORT` | `6379` | Host port mapped to Redis. |

## Run with Docker Compose

From the repository root, start PostgreSQL and Redis:

```sh
docker compose up -d postgres redis
docker compose ps
```

On a brand-new database, apply the schema migrations once:

```sh
for migration in internal/database/migrations/*.up.sql; do
  docker compose exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "$migration"
done
```

The SQL migrations are not currently run automatically by `main.go`. Apply them only once to a fresh database; do not rerun them against a database where the tables already exist.

Build and start the API:

```sh
docker compose up --build -d api
docker compose ps
```

Check that the API and both dependencies are available:

```sh
curl http://localhost:8080/health
```

Expected response when all services are healthy:

```json
{"checks":{"postgres":"ok","redis":"ok"},"status":"ok"}
```

To stop the services and keep their data:

```sh
docker compose down
```

The database and Redis data live in Docker volumes. `docker compose down -v` removes those volumes and permanently deletes their local data.

## Run the API locally

Docker can run only the dependencies while Go runs the API on your machine:

```sh
docker compose up -d postgres redis
```

Create `.env` from `.env.example` if you do not already have one, then apply the schema migrations once using the command above. The local `.env` sample connects to `localhost:5432` and `localhost:6379`.

Download modules and start the API:

```sh
go mod download
go run .
```

The API listens on `http://localhost:8080` by default. Press `Ctrl+C` to stop it.

## PostgreSQL connection guides

- [Connect with the PostgreSQL terminal (`psql`)](docs/postgres-terminal.md)
- [Connect with DBeaver](docs/postgres-dbeaver.md)

## API guide

Base path: `/api/v1/products`

| Method | Path | Description |
| --- | --- | --- |
| `POST` | `/api/v1/products` | Create a Product. Returns `201 Created`. |
| `GET` | `/api/v1/products` | List Products. Supports `page` and `limit` query parameters. |
| `GET` | `/api/v1/products/:id` | Get one Product. Redis caches this response. |
| `PUT` | `/api/v1/products/:id` | Replace a Product's editable fields and invalidate its cache. |
| `DELETE` | `/api/v1/products/:id` | Delete a Product and invalidate its cache. Returns `204 No Content`. |

Product JSON fields:

- `name`: required string, up to 160 characters.
- `description`: optional string, up to 5,000 characters.
- `price_cents`: non-negative integer, stored in cents. If omitted, it defaults to `0`.

Create a Product:

```sh
curl -X POST http://localhost:8080/api/v1/products \
  -H 'Content-Type: application/json' \
  -d '{"name":"Coffee","description":"Ground coffee","price_cents":999}'
```

List Products (default page `1`, default limit `20`, maximum limit `100`):

```sh
curl 'http://localhost:8080/api/v1/products?page=1&limit=20'
```

Fetch, update, or delete a Product by ID:

```sh
curl http://localhost:8080/api/v1/products/1

curl -X PUT http://localhost:8080/api/v1/products/1 \
  -H 'Content-Type: application/json' \
  -d '{"name":"Coffee","description":"Updated description","price_cents":1099}'

curl -X DELETE http://localhost:8080/api/v1/products/1
```

Successful create, read, update, and list responses wrap Product data in a `data` field. List responses also include `meta` with `page`, `limit`, and `total`. Errors return JSON with an `error` field.

## Checks

Run the Go package checks from the repository root:

```sh
go fmt ./...
go test ./...
go vet ./...
```
