---
id: term:auto-instrumentation
type: term
title: Auto Instrumentation
---
Auto instrumentation means language or runtime tooling emits OpenTelemetry without application code changes.

```yaml
usage:
  product_role: flow:process-wrapper should set exporter env vars compatible with common auto instrumentation tools
  supported_model:
    dotnet: flow:process-dotnet acquires and activates platform-specific CLR profiler and startup hook files
    java: flow:process-java acquires and activates the OpenTelemetry Java agent
    node: flow:process-node acquires and preloads the OpenTelemetry Node.js registration module
    python: flow:process-python discovers the project runtime and provisions or activates zero-code tooling
    go: application instrumentation and SDK setup are developer-owned; wrapper only redirects configured exporters
  constraints:
    - wrapper does not create telemetry unless the runtime agent, launcher, or application SDK is active
    - language-specific activation remains outside flow:process-wrapper
    - flow:process-python may install only OpenTelemetry tooling; application dependencies remain developer-owned
    - print exact environment variables for manual use in flow:standalone-collector
related:
  - flow:process-wrapper
  - flow:process-java
  - flow:process-dotnet
  - flow:process-node
  - flow:process-python
  - flow:download-dotnet-instrumentation
  - flow:download-java-agent
  - flow:download-node-instrumentation
  - flow:download-python-instrumentation
  - flow:standalone-collector
```
