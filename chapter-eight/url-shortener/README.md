# URL Shortener

A small URL shortener built with Go, Gin, PostgreSQL, Redis, Snowflake IDs and Base62 encoding.

## Run with Docker Compose

Requirements: Docker Engine and Docker Compose.

```bash
docker compose up --build -d
docker compose ps
docker compose logs -f api
```

Open the frontend at <http://localhost:8080>.

- Health check: <http://localhost:8080/health>
- Swagger UI: <http://localhost:8080/swagger/index.html>

Stop the services:

```bash
docker compose down
```

The PostgreSQL data is stored in the `url_shortener_postgres_data` named volume. Do not use `docker compose down -v` unless you intentionally want to delete that data.

## API

Create a short URL:

```bash
curl -X POST http://localhost:8080/shorten \
  -H 'Content-Type: application/json' \
  -d '{"original_url":"https://www.youtube.com/"}'
```

Follow a short URL:

```bash
curl -i http://localhost:8080/SHORT_CODE
```

The API returns an existing short code when the exact original URL has already been saved. Redirect lookups check Redis first, then PostgreSQL; successful database lookups are cached in Redis for 24 hours.

## Services

- **PostgreSQL** persists URL records.
- **Redis** caches `short_code -> original_url` mappings.
- **Snowflake** generates unique numeric IDs.
- **Base62** converts numeric IDs into compact short codes.
- **Gin** serves the frontend, API and Swagger UI.

## Configuration

The Compose file supplies the container connection settings. `APP_BASE_URL` is optional. Leave it empty to derive the short URL origin from the incoming request. Set it to a public origin (for example `https://short.example.com`) when deploying behind a domain or reverse proxy.
