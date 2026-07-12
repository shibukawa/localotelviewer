---
id: requirement:ephemeral-local-first
type: requirement
title: Ephemeral Local First
---
The product optimizes for immediate local feedback and may discard all telemetry when the process exits.

```yaml
requirements:
  persistence:
    default: none
    acceptable_loss: all data lost on exit
    optional_internal_store: duckdb or embedded store only if it simplifies implementation
  operation:
    install_surface: single Go CLI binary preferred
    required_external_services: none for primary workflow
    docker_compose: acceptable secondary workflow
  scale:
    target: local development session
    retention: bounded memory or short session window
references:
  - vision:local-otel-viewer
  - policy:storage-policy
```

