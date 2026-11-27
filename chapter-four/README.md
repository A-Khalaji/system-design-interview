# Chapter 4: Rate Limiter

Implementation and stress-testing workspace focused on rate-limited API handling, relational persistence, and concurrent request benchmarking[cite: 1].

## Modules & Key Code Touchpoints

* **`rate-limiter/`** — Containerized Go service with Swagger documentation:
  * `cmd/api/main.go` & `cmd/api/router.go`: Service bootstrap, middleware/route wiring, and HTTP server setup[cite: 1].
  * `internal/handler/item.go`: HTTP endpoint handlers where requests and rate-limit behavior are exercised[cite: 1].
  * `internal/database/postgres.go`: PostgreSQL database connection and persistence layer[cite: 1].
  * `internal/model/item.go`: Core data model definitions[cite: 1].
  * `docs/swagger.yaml`, `docs/swagger.json`, `docs/docs.go`: API specification and embedded Swagger docs[cite: 1].
  * `compose.yml`, `dockerfile`, `.env`: Multi-container orchestration and runtime configuration[cite: 1].
* **`benchmark-tui/`** — Go terminal load generator (`main.go`, `go.mod`, `go.sum`) plus compiled `benchmark` binary to send burst/concurrent traffic and observe throttling behavior[cite: 1].

## What Stands Out (Strengths in the Code)

* **Clear Layered Boundaries**: Clean separation across `cmd/api`, `internal/handler`, `internal/database`, and `internal/model` keeps routing, business/handler logic, and persistence decoupled[cite: 1].
* **Built-In Load Testing Companion**: Having `benchmark-tui/` right next to `rate-limiter/` makes verifying request limits under burst traffic straightforward[cite: 1].
* **Documented API Surface**: Keeping `docs/` (`swagger.yaml`, `swagger.json`, `docs.go`) in sync with handlers provides clear request/response visibility[cite: 1].
