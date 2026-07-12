---
id: policy:storage-policy
type: policy
title: Storage Policy
---
Storage policy forbids mandatory durable infrastructure and permits only local ephemeral implementation details.

```yaml
rules:
  - id: no_required_database_service
    statement: product must not require Postgres, ClickHouse, Elasticsearch, object storage, or hosted SaaS
  - id: memory_first
    statement: default store is process memory with bounded retention
  - id: embedded_optional
    statement: embedded DuckDB or similar local file may be used only to simplify implementation or queries
  - id: persistence_off_by_default
    statement: any file persistence must be explicit and non-primary
references:
  - requirement:ephemeral-local-first
  - data:telemetry-store
```

