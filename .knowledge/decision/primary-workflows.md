---
id: decision:primary-workflows
type: decision
title: Primary Workflows
---
The product supports both process wrapper and standalone collector workflows, with process wrapper as the ideal quick-start path.

```yaml
decision:
  primary: flow:process-wrapper
  specialized:
    dotnet_zero_code: flow:process-dotnet
    java_zero_code: flow:process-java
    node_zero_code: flow:process-node
    python_zero_code: flow:process-python
  secondary: flow:standalone-collector
reasoning:
  process_wrapper:
    benefit: fastest local feedback for active zero-code instrumentation or an already instrumented Go application
    risk: environment variable defaults differ between language SDKs
  standalone_collector:
    benefit: works with existing apps, Docker Compose, and manual exporter configuration
    risk: requires user to point exporters at endpoint
  specialized_helpers:
    benefit: replace sample-specific shell setup with direct language-aware commands
    boundary: keep flow:process-wrapper as the command for Go and already instrumented JVM or native applications
references:
  - flow:process-wrapper
  - flow:process-java
  - flow:process-dotnet
  - flow:process-node
  - flow:process-python
  - flow:standalone-collector
  - term:auto-instrumentation
  - policy:upstream-forwarding
```
