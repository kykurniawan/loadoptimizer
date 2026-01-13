# SmartLoad Optimization API

A REST API service that optimizes truck load combinations to maximize revenue while respecting weight, volume, and compatibility constraints.

## How to run

```bash
git clone github.com/kykurniawan/loadptimizer
cd loadptimizer
docker compose up --build
```

Service will be available at http://localhost:8080

## Health check

```bash
curl http://localhost:8080/healthz
```

## Example request

```bash
curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
  -H "Content-Type: application/json" \
  -d @sample-request.json
```

### Request format

```json
{
  "truck": {
    "id": "truck-123",
    "max_weight_lbs": 44000,
    "max_volume_cuft": 3000
  },
  "orders": [
    {
      "id": "ord-001",
      "payout_cents": 250000,
      "weight_lbs": 18000,
      "volume_cuft": 1200,
      "origin": "Los Angeles, CA",
      "destination": "Dallas, TX",
      "pickup_date": "2025-12-05",
      "delivery_date": "2025-12-09",
      "is_hazmat": false
    }
  ]
}
```

### Response format

```json
{
  "truck_id": "truck-123",
  "selected_order_ids": ["ord-001", "ord-002"],
  "total_payout_cents": 430000,
  "total_weight_lbs": 30000,
  "total_volume_cuft": 2100,
  "utilization_weight_percent": 68.18,
  "utilization_volume_percent": 70.0
}
```

## Algorithm

Greedy algorithm that maximizes payout while respecting:
- Weight and volume capacity
- Route compatibility (same origin/destination)
- Time windows (pickup ≤ delivery date)

## Local development

```bash
go mod download
go run ./cmd/optimizer
```

## Project structure

```
.
├── cmd/optimizer/main.go      # Entry point
├── internal/
│   ├── handlers/              # HTTP handlers
│   ├── models/                # Data models
│   └── services/              # Optimization logic
├── Dockerfile
├── docker-compose.yml
└── sample-request.json
```

## Tech stack

- Go 1.21
- Fiber v2
- Docker
