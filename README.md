# Incident Management System (IMS)

A mission‑critical system for high‑volume signal ingestion (up to 10,000 signals/sec) with async processing, debouncing, and real‑time dashboard.

## Status

| Component | Status |
|-----------|--------|
| Backend (Go) | ✅ Complete |
| Frontend (React + TypeScript) | ✅ Complete |
| CI/CD Pipeline | ✅ Complete |
| Documentation | ✅ Complete |
| Tests (Backend & Frontend) | ✅ Complete |

## Architecture Flow

```mermaid
flowchart LR
    A[Client Signals] --> B[Ingestion API / Rate Limiter]
    B --> C{Debounce Manager}
    C -->|100+ signals| D[Create Work Item]
    C -->|Raw payload| E[(MongoDB)]
    D --> F[(PostgreSQL)]
    F --> G[State Machine: Open → Investigating → Resolved → Closed]
    G --> H[RCA Required for Closed]
    H --> I[MTTR Calculation]
    C --> J[(Redis Cache)]
    J --> K[Real-time Dashboard]
    style A fill:#f9f,stroke:#333
    style K fill:#bbf,stroke:#333
```

See [architecture.md](architecture.md) for the full architecture diagram including the CI pipeline flow.

## Quick Start

### Prerequisites
- Docker Engine ≥ 20.10
- Docker Compose V2

### Run with Docker
```bash
docker-compose up -d --build
```
- **Dashboard**: http://localhost:3080
- **API**: http://localhost:8080
- **Health**: http://localhost:8080/health

### Local Development
```bash
# Backend
cd backend && go run cmd/main.go

# Frontend
cd frontend && npm install && npm run dev
```

## Project Structure

```
ims-project/
├── backend/          # Go backend (Gin, MongoDB, PostgreSQL, Redis)
├── frontend/         # React + TypeScript + Vite dashboard
├── scripts/          # Mock data & failure simulation
├── .github/workflows/# CI/CD pipeline
├── architecture.md    # Detailed architecture & patterns
└── README.md
```

## Key Features

- **High‑throughput ingestion** — 10,000 signals/sec with token‑bucket rate limiter
- **Debounce engine** — groups signals per component (10s window / 100 signal threshold)
- **State machine** — strict WorkItem lifecycle (State Pattern)
- **Strategy‑based alerting** — severity P0–P3 dispatch strategies
- **Hot‑path caching** — Redis (or in‑memory fallback) for dashboard state
- **RCA enforcement** — closing a WorkItem requires an attached RCA; MTTR auto‑calculated
- **CI/CD** — GitHub Actions: tests → Docker build → push → staging deploy

## Design Patterns

- **State Pattern** — `WorkItemState` transitions validated by behavior objects
- **Strategy Pattern** — `AlertStrategy` per severity level (P0–P3)
- **Dependency Injection** — stores and caches injected for testability

## CI/CD Pipeline

The GitHub Actions workflow (`.github/workflows/ci.yml`) runs on every push/PR to `main`:

1. **Backend Tests** — Go unit & integration tests
2. **Frontend Tests** — Vitest + @testing‑library/react
3. **Docker Build & Push** — backend & frontend images to registry
4. **Deploy to Staging** — automated staging deployment

## Mock Data

Automatically generate random signals to populate the dashboard:

```bash
# Run the signal generator (requires curl and bash)
scripts/generate_signals.sh  is a manual mock‑data generator meant for testing   
  the dashboard; it isn’t wired into any Git hook, CI step, or system service, so it won’t run     automatically when an incident occurs. To make it fire automatically you’ll need to add a trigger 
  yourself—e.g., place a call to the script in an appropriate Git hook (like post‑receive), or schedule it with a cron job or Windows Task Scheduler that runs whenever the incident‑detection process fires.
# It will continuously send signals for random components.
# Stop with: kill %1
```

You can also send a quick batch of 100 signals for a specific component:
```bash
for i in $(seq 1 100); do
  curl -s -X POST http://localhost:8080/ingest \
    -H "Content-Type: application/json" \
    -d "{\"component_id\":\"your-component\",\"signal_type\":\"error\",\"details\":{\"msg\":\"test\"}}"
done
```

## Observability

- `GET /health` — health check endpoint
- Throughput metrics logged every 5 seconds
- Graceful degradation when MongoDB/PostgreSQL are unavailable

---

*Ready for high‑signal, mission‑critical operation.*
