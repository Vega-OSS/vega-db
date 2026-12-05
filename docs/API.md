# Vega API Reference

## Internal gRPC API (`vega.v1.VegaKVService`)

- `Put(key, value) -> seq_id`
- `Get(key) -> (value, found)`
- `Delete(key) -> seq_id`
- `Scan(start_key, end_key, limit) -> items[]`
- `Stats() -> StatsResponse`
- `TriggerGC() -> TriggerGCResponse`
- `Health() -> HealthResponse`

## REST Proxy Sidecar (`vegaproxy`)

- `PUT /api/v1/kv/{key}`
- `GET /api/v1/kv/{key}`
- `DELETE /api/v1/kv/{key}`
- `GET /api/v1/scan?start=...&end=...&limit=...`
- `GET /api/v1/stats`
- `POST /api/v1/gc`
- `GET /healthz`
