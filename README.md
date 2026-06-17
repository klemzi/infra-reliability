# infra reliability lab
 A small go based inference service stub used to simulate latency and memory pressure.

## App Run

```bash
cd app/server
LATENCY_MS=1000 MEMORY_MB=50 go run main.go
```

## Configuration
- `PORT` - port the server listens on (default: `8080`)
- `LATENCY_MS` - simulated latenency on each `/predict` request in milliseconds (default: `0`, no delay)
- `MEMORY_MB` - megabytes of memory allocated and held during each `/predict` request (default: `0`, no extra memory)

## Endpoints
- `POST /predict` - sumulates an inference response
- `GET /healthz`  - liveness endpoint
- `GET /readyz`   - readiness endpoint
- `GET /metrics`  - metrics endpoint
