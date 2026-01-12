# Integration Console

A small admin dashboard for managing API integrations. Built as a proof-of-concept to demonstrate Vue 3 + Go skills.

## About

This project was built in roughly 8 hours as a quick demo. The focus was on getting a functional full-stack app running with proper architecture, not on fancy UI design. Styling is kept simple on purpose - Tailwind utility classes, dark theme, nothing fancy. It works, it's clean, and it shows the core concepts.

## What it does

- Register/login with JWT auth
- Dashboard showing integration stats
- CRUD for API integrations (webhooks, API keys, etc.)
- Built-in API tester to check if connections work
- Demo integrations with real public APIs (JSONPlaceholder, HTTPBin, etc.)

## Tech Stack

| Layer | Tech |
|-------|------|
| Frontend | Vue 3, TypeScript, Vite, Pinia, Tailwind |
| Backend | Go, Gin, PostgreSQL |
| Auth | JWT |
| Deployment | Docker, Kubernetes manifests |

## Quick Start

**1. Backend**

Create `backend/.env`:
```
PORT=8080
JWT_SECRET=some-secret-key
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_password
DB_NAME=integration_console
DB_SSLMODE=disable
```

Then:
```bash
cd backend
go mod tidy
go run cmd/main.go
```

**2. Frontend**
```bash
cd frontend
npm install
npm run dev
```

Open http://localhost:5173, register a new account, and you'll see some demo integrations ready to test.

## Project Structure

```
backend/
  cmd/main.go          # entry point
  internal/
    handlers/          # HTTP handlers
    models/            # data types
    middleware/        # JWT auth
    database/          # postgres connection

frontend/
  src/
    views/             # pages (Login, Dashboard, Integrations, ApiConsole)
    components/        # shared components
    stores/            # pinia state
    api/               # axios client

deploy/k8s/            # kubernetes manifests (optional)
docker-compose.yml     # run everything with docker
```

## Notes

- UI is intentionally simple. This is a demo, not a production app.
- New users get seeded with demo integrations that hit real public APIs.
- The "Test" button actually makes HTTP requests to the integration endpoints.
- K8s manifests are included but not tested in a real cluster - they're there to show I understand the concepts.

## Possible Extensions

If this were a real product, next steps could include:
- **Kazaam** for JSON transformations between different API formats
- **Kafka** for async event processing (e.g. webhook retries, event logging)
- Proper monitoring with Prometheus/Grafana
- Rate limiting and request queuing
- OAuth2 flows for third-party integrations

## License

MIT
