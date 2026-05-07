# IMS Project Architecture

## Overview

```mermaid
flowchart LR
    subgraph CI[CI Pipeline]
        CI1[Run Backend Tests]
        CI2[Run Frontend Tests]
        CI3[Build Docker Images]
        CI4[Push to Registry]
        CI5[Deploy to Staging]
    end
    subgraph UserFlow[User Interaction]
        UF1[User]
        UF2[Frontend (React)]
        UF3[Backend API (Go)]
        UF4[MongoDB]
        UF5[PostgreSQL]
        UF6[Redis Cache]
    end
    UF1 --> UF2 --> UF3 --> UF4
    UF3 --> UF5
    UF3 --> UF6
    CI1 --> CI2 --> CI3 --> CI4 --> CI5
```
The Incident Management System (IMS) is a full-stack application for ingesting, processing, and managing incident signals. It uses a Go backend with a React frontend, supported by MongoDB, PostgreSQL, and Redis.

## Backend (Go)
- **Structure**: Standard Go layout with `cmd/`, `internal/` packages.
- **Core packages**:
  - `model` – defines domain types: `Signal`, `WorkItem`, `RCA`, `WorkItemState`, and state transition logic.
  - `repo` – data access layer:
    - `mongo.go` – MongoDB store for raw signals.
    - `postgres.go` – PostgreSQL (or in‑memory mock) store for work items and RCAs.
    - `redis.go` – caching interface (`CacheStore`) with implementations: `InMemoryCache` (default) and `RedisCache` (when `REDIS_ADDR` is set).
  - `debounce` – manages signal debouncing per component, creating a `WorkItem` after a timeout or threshold.
  - `alerting` – implements the **Strategy Pattern** for alerting: `AlertStrategy` interface with concrete strategies per severity (P0–P3). Dispatched via `AlertDispatcher`.
  - `service` – business‑logic layer: `Service` struct wires together stores, debouncer, and alerting; exposes HTTP handlers.
- **Patterns used**:
  - **State Pattern** – `WorkItemState` transitions are validated by dedicated state behavior objects (`openState`, `investigatingState`, `resolvedState`, `closedState`), enforcing strict lifecycle: OPEN → INVESTIGATING → RESOLVED → CLOSED.
  - **Strategy Pattern** – alerting severity mapped to separate strategy objects.
  - **Debounce Pattern** – signals are buffered per component and flushed after 10 s or 100 signals.
- **HTTP API endpoints**:
  - `POST /ingest` – ingest a signal.
  - `GET /workitems` – list work items.
  - `GET /signals` – list recent signals.
  - `POST /workitems/{id}/state` – update work‑item state.
  - `POST /workitems/{id}/rca` – submit RCA for a work item.
  - `GET /health` – health check.
- **Configuration**: environment variables `MONGO_URI`, `POSTGRES_DSN`, `REDIS_ADDR`.

## Frontend (React + TypeScript)
- **Stack**: React 18, React Router v6, Axios, Tailwind CSS, Vite.
- **Structure**:
  - `src/pages/` – `Dashboard.tsx` (list of work items), `IncidentDetail.tsx` (detail view).
  - `src/components/` – reusable UI components: `Layout`, `Navbar`, `LiveFeed`, `IncidentDetail`.
  - `src/services/api.ts` – Axios‑based API client.
  - `src/types/index.ts` – TypeScript types mirroring backend models.
- **Testing**: Vitest + @testing‑library/react for component tests.

## Docker & Orchestration
- **Services** (see `docker-compose.yml`):
  - `api` – Go backend, built from `backend/Dockerfile`.
  - `frontend` – Nginx‑served React app, built from `frontend/Dockerfile`.
  - `mongo` – MongoDB 6.
  - `postgres` – PostgreSQL 15‑alpine.
  - `redis` – Redis 7‑alpine.
- **Frontend Dockerfile** uses multi‑stage build: Node (Alpine) → Nginx, with `--no-optional` to avoid native‑module failures.

## Caching
- A `CacheStore` interface abstracts caching. The backend defaults to an in‑memory cache but switches to Redis when `REDIS_ADDR` is defined. The cache holds work‑item state for fast dashboard queries.

## State Management (Backend)
- `WorkItemState` transitions follow a strict state machine:
  - OPEN → INVESTIGATING → RESOLVED → CLOSED
  - CLOSED is a terminal state.
  - Transition to CLOSED requires an RCA to be linked.
- Validation is centralized in `model.ValidateTransition`, using encapsulated state behavior objects.

## Alerting
- Each severity level (P0–P3) has a dedicated `AlertStrategy`. The `AlertDispatcher` selects the appropriate strategy based on severity and dispatches the alert.
- P0: critical (e.g., RDBMS failure) – triggers on‑call.
- P1: high – service degradation.
- P2: medium – cache/non‑critical issues.
- P3: low – minor issues.

## Testing
- **Backend**: Go standard tests for model (state transitions), debounce logic, and service integration.
- **Frontend**: Vitest with jsdom environment for component rendering.
- **CI**: GitHub Actions workflow runs backend tests, frontend tests, builds Docker images, and verifies Docker Compose startup.

## Development Workflow
1. Clone repo, run `docker-compose up --build` to start all services.
2. Frontend dev server: `cd frontend && npm run dev` (proxies `/api` to backend).
3. Backend dev: `cd backend && go run cmd/main.go`.

## File Structure
```
ims-project/
├── backend/
│   ├── cmd/main.go
│   ├── internal/
│   │   ├── alerting/strategy.go
│   │   ├── debounce/debounce.go
│   │   ├── model/model.go, state.go
│   │   ├── repo/mongo.go, postgres.go, redis.go
│   │   └── service/service.go
│   ├── Dockerfile
│   └── go.mod, go.sum
├── frontend/
│   ├── src/
│   │   ├── components/
│   │   ├── pages/
│   │   ├── services/api.ts
│   │   └── types/index.ts
│   ├── Dockerfile
│   ├── vite.config.ts
│   └── package.json
├── docker-compose.yml
├── ARCHITECTURE.md
└── README.md
```
