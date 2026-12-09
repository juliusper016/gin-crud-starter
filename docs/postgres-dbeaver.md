# Connect to PostgreSQL with DBeaver

This guide connects DBeaver running on your computer to the PostgreSQL service started by Docker Compose.

## Start PostgreSQL

From the repository root, create `.env` from the sample only if you do not already have a local environment file, then start PostgreSQL:

```sh
[ -f .env ] || cp .env.example .env
docker compose up -d postgres
docker compose ps postgres
```

Wait until the service reports `healthy`. Find the host port if you changed the default:

```sh
docker compose port postgres 5432
```

## Create the DBeaver connection

1. In DBeaver, select **Database → New Database Connection**.
2. Choose **PostgreSQL**. If prompted, allow DBeaver to download its PostgreSQL driver.
3. Enter the connection values:

   | DBeaver field | Value |
   | --- | --- |
   | Host | `localhost` |
   | Port | `5432`, or the host port shown by `docker compose port postgres 5432` |
   | Database | The `POSTGRES_DB` value in `.env` (sample default: `appdb`) |
   | Username | The `POSTGRES_USER` value in `.env` (sample default: `appuser`) |
   | Password | The `POSTGRES_PASSWORD` value in `.env` |

4. Open the **SSL** settings and set SSL mode to **disable** for the local Compose database.
5. Select **Test Connection**, then select **Finish** if the test succeeds.

Use the values from your own `.env`; the sample values are for local development. Do not copy a real password into documentation or share it in chat.

## Browse and query the schema

Open the connection in DBeaver's Database Navigator. After applying the migrations, expand **Databases → appdb → Schemas → public → Tables**. The migrations create `products` and `categories`.

You can also open a SQL Editor and run:

```sql
SELECT current_database(), current_user;

SELECT table_name
FROM information_schema.tables
WHERE table_schema = 'public'
  AND table_type = 'BASE TABLE'
ORDER BY table_name;
```

The API does not currently apply migrations on startup. On a fresh database, use the one-time migration command in [the terminal guide](postgres-terminal.md). Skip it if the tables already exist.

## If the connection fails

- Confirm PostgreSQL is running and healthy with `docker compose ps postgres`.
- Confirm the published port with `docker compose port postgres 5432`. DBeaver on your computer must use the **host** port, not the container's internal port if you changed the mapping.
- If host port `5432` is occupied, set `POSTGRES_HOST_PORT=5433` in `.env`, run `docker compose up -d postgres`, and use port `5433` in DBeaver.
- If DBeaver itself runs in a container on the same Compose network, use host `postgres` and port `5432`; `localhost` would refer to the DBeaver container.
- If authentication fails, compare the database name, username, and password in DBeaver with the corresponding values in your local `.env`.
