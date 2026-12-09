# Connect to PostgreSQL from a terminal

This guide connects to the PostgreSQL container from either `psql` inside Docker or a `psql` client installed on your computer.

## Start PostgreSQL

Run these commands from the repository root. Create `.env` from the safe sample only if the file does not already exist:

```sh
[ -f .env ] || cp .env.example .env
docker compose up -d postgres
docker compose ps postgres
```

Wait until the PostgreSQL service reports `healthy`.

## Open `psql` in the PostgreSQL container

This method does not require installing `psql` on your computer and reads the username and database configured on the container:

```sh
docker compose exec postgres sh -c 'exec psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
```

At the `psql` prompt, useful commands include:

```text
\conninfo
\l
\dt
\d products
\d categories
SELECT id, name, price_cents FROM products ORDER BY id DESC LIMIT 20;
\q
```

`\q` exits `psql`.

## Connect with `psql` installed on your computer

The Compose file publishes PostgreSQL on the host port in `POSTGRES_HOST_PORT` (default `5432`). Use the host address and port, then enter the `POSTGRES_PASSWORD` value from your local `.env` when prompted:

```sh
psql -h 127.0.0.1 -p 5432 -U appuser -d appdb
```

Replace `5432`, `appuser`, and `appdb` if your `.env` uses different values. Do not put the password directly in the command; `psql` will prompt for it.

To see the published port when it differs from the default:

```sh
docker compose port postgres 5432
```

## Create the tables on a fresh database

The API does not currently apply migrations on startup. For a new database, apply each `*.up.sql` file once, in order:

```sh
for migration in internal/database/migrations/*.up.sql; do
  docker compose exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' < "$migration"
done
```

This creates the `products` and `categories` tables. Do not rerun these files on a database where the tables already exist. The `*.down.sql` files remove tables; use them only when you intend to delete that schema and its data.

## Troubleshooting

- If `psql` reports connection refused, check `docker compose ps postgres` and wait for the service to become healthy.
- If host port `5432` is already in use, set `POSTGRES_HOST_PORT=5433` in `.env`, then run `docker compose up -d postgres`. Connect to port `5433` from the host. The API container continues to use the internal port `5432`.
- From another container on the Compose network, use host `postgres` and port `5432`. `localhost` inside a container refers to that container itself.
- `docker compose down` stops the containers but preserves database data. `docker compose down -v` also deletes the database volume.
