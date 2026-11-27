# Chapter 1: Scaling & Reverse Proxies / Load Balancers

Practical exploration of horizontal scaling, reverse proxy routing, database replication entrypoints, and interactive load testing from the command line[cite: 1].

## Modules & Key Code Touchpoints

* **`distributed-nginx/`** — Combines a Go API with **NGINX** and **PostgreSQL** replication:
  * `nginx/default.conf`: Reverse proxy and routing configuration in front of the Go backend[cite: 1].
  * `postgres/replica-entrypoint.sh`: Container entrypoint script for setting up/initializing PostgreSQL replica behavior[cite: 1].
  * `cmd/api/main.go` & `cmd/api/router.go`: Application startup and HTTP route registration[cite: 1].
  * `internal/handler/item.go`, `internal/database/postgres.go`, `internal/model/item.go`: Request handling, Postgres connection logic, and item domain model[cite: 1].
* **`distributed-traefik/`** — Mirrors the Go API + Postgres pattern (`cmd/api/main.go`, `cmd/api/router.go`, `internal/handler/item.go`, `internal/database/postgres.go`, `internal/model/item.go`) wired with **Traefik** via `compose.yml` and `.env`[cite: 1].
* **`plane/`** — Lean reference Go + PostgreSQL service (`cmd/api/main.go`, `cmd/api/router.go`, `internal/handler/item.go`, `internal/database/postgres.go`, `internal/model/item.go`, `compose.yml`) useful as a clean baseline[cite: 1].
* **`benchmark-tui/`** — Interactive terminal UI (`main.go`, `go.mod`, `go.sum`) and prebuilt `benchmark` binary for driving and observing load tests against endpoints[cite: 1].
* **`slides/`** — *System Design Interview: An Insider's Guide* presentation deck (`.pptx`) for conceptual review[cite: 1].

## What Stands Out (Strengths in the Code)

* **Side-by-Side Proxy Comparison**: Having both `distributed-nginx/` (`nginx/default.conf`) and `distributed-traefik/` makes it easy to compare proxy configs and container orchestration side by side[cite: 1].
* **Infrastructure + App Together**: Including `postgres/replica-entrypoint.sh` alongside Go database code (`internal/database/postgres.go`) bridges application code with data-tier setup[cite: 1].
* **Feedback Loop via TUI**: Pairing APIs with `benchmark-tui/` lets you test scaling assumptions immediately instead of guessing[cite: 1].
