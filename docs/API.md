# Vega API Reference

## Internal gRPC API (`vega.v1.VegaKVService`)

- `Put(key, value) -> seq_id`
- `Get(key) -> (value, found)`
- `Delete(key) -> seq_id`
- `Scan(start_key, end_key, limit) -> items[]`
- `Stats() -> StatsResponse`
- `TriggerGC() -> TriggerGCResponse`
- `Health() -> HealthResponse`

