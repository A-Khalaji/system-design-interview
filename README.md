# System Design Interview — Hands-On Implementations

Practical, containerized system design implementations and benchmarking tools inspired by *System Design Interview: An Insider's Guide*, built primarily with **Go**, **Docker Compose**, and **PostgreSQL** alongside reverse proxies, caching, and load-testing TUIs.

## Repository Structure

* **`chapter-one/`**: Scaling from zero to millions of users—reverse proxies/load balancers (NGINX and Traefik), multi-service setups, presentation slides, and a terminal benchmarking TUI.
* **`chapter-four/`**: Rate limiting architecture—a rate-limiter service backed by PostgreSQL and Docker Compose, paired with a terminal benchmarking TUI.
* **`chapter-eight/`**: URL shortener system—ID generation, encoding, Redis caching, PostgreSQL persistence, OpenAPI/Swagger specs, web UI, and architecture diagrams.

## Common Tech Stack & Conventions

* **Language & Tooling**: Go modules (`go.mod` / `go.sum`), `cmd/api` entrypoints, and `internal/` domain packages (`handler`, `database`, `model`, `service`, etc.).
* **Containerization**: `dockerfile` and `compose.yml` definitions for local multi-service orchestration.
* **API Documentation**: OpenAPI / Swagger artifacts (`swagger.yaml`, `swagger.json`, `docs.go`) in service implementations.

## Getting Started

1. Navigate into a specific chapter and sub-project directory (for example, `chapter-one/distributed-nginx`, `chapter-four/rate-limiter`, or `chapter-eight/url-shortener`).
2. Review any local environment configuration (such as `.env` or `compose.yml`) for service ports and database settings.
3. Start the stack with Docker Compose or run Go services/TUIs directly using the Go toolchain.
