# Chapter 8: Design a URL Shortener

A full-stack URL shortening implementation covering ID generation, short-code encoding, cache-aside/fast lookups with Redis, durable storage in PostgreSQL, a browser UI, and architecture visuals[cite: 1].

## Modules & Key Code Touchpoints

* **`url-shortener/`** — Go backend, Swagger docs, and static web client:
  * `cmd/api/main.go` & `cmd/api/router.go`: Server initialization, route registration, and redirect/shortening endpoints[cite: 1].
  * `cmd/api/docs/` (`swagger.yaml`, `swagger.json`, `docs.go`): OpenAPI documentation for the URL shortener endpoints[cite: 1].
  * `internal/conversion/idgen.go`: Generates unique numeric/base identifiers for new URLs[cite: 1].
  * `internal/conversion/encoding.go`: Encodes/decodes IDs into compact short-link strings[cite: 1].
  * `internal/service/url.go`: Orchestrates URL creation, encoding/ID generation, caching, and persistence[cite: 1].
  * `internal/handler/url.go`: HTTP handlers translating requests/redirects and invoking `internal/service/url.go`[cite: 1].
  * `internal/cache/redis.go`: Redis client and caching operations for fast short-URL resolution[cite: 1].
  * `internal/database/postgres.go`: PostgreSQL persistence for durable URL mappings[cite: 1].
  * `internal/model/url.go`: URL entity/model definitions[cite: 1].
  * `web/index.html`: Frontend interface for interacting with the shortener[cite: 1].
  * `dockerfile`, `.dockerignore`, `compose.yml`: Container build and multi-service local stack[cite: 1].
* **`panel/`** — Architecture and flow diagrams (`flow.png`, `example.png`)[cite: 1].
* **`dump.rdb`** — Redis persistence snapshot file[cite: 1].

## What Stands Out (Strengths in the Code)

* **Best Modular Decomposition in the Repo**: `chapter-eight/url-shortener` goes deepest into domain separation—isolating `internal/conversion` (`idgen.go`, `encoding.go`), `internal/service` (`url.go`), `internal/cache` (`redis.go`), and `internal/database` (`postgres.go`) rather than putting everything in handlers[cite: 1].
* **True End-to-End Slice**: Connects ID generation and encoding all the way to Redis + Postgres, `web/index.html`, and `compose.yml`[cite: 1].
* **Visual + Code Alignment**: Having `panel/flow.png` and `panel/example.png` alongside the service makes tracing write and redirect paths much easier[cite: 1].
