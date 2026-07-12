---
id: policy:network-policy
type: policy
title: Local Network Policy
---
Local network policy keeps the default receiver private to the developer machine.

```yaml
defaults:
  bind: 127.0.0.1
  auth: none
  cors: allow local UI only
configurable:
  bind_all_interfaces:
    flag: explicit only
    risk: exposes telemetry to local network
  ports:
    behavior: choose available ports or fail with clear message
  unix_domain_socket:
    status: advanced optional receiver
    constraint: not used by flow:process-wrapper because zero-code SDK environment configuration is not portable
references:
  - api:otlp-ingest
  - ui:web-viewer
```
