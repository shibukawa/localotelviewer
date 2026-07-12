---
id: decision:primary-workflows
type: decision
title: Primary Workflows
---
The product supports both process wrapper and standalone collector workflows, with process wrapper as the ideal quick-start path.

```yaml
decision:
  primary: flow:process-wrapper
  secondary: flow:standalone-collector
reasoning:
  process_wrapper:
    benefit: fastest local feedback for active zero-code instrumentation or an already instrumented Go application
    risk: environment variable defaults differ between language SDKs
  standalone_collector:
    benefit: works with existing apps, Docker Compose, and manual exporter configuration
    risk: requires user to point exporters at endpoint
references:
  - flow:process-wrapper
  - flow:standalone-collector
  - term:auto-instrumentation
  - policy:upstream-forwarding
```
