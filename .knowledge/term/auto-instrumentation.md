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
    zero_code_languages: runtimes with an installed and activated OpenTelemetry zero-code agent or launcher
    go: application instrumentation and SDK setup are developer-owned; wrapper only redirects configured exporters
  constraints:
    - wrapper does not create telemetry unless the runtime agent, launcher, or application SDK is active
    - language-specific agent installation and activation remain outside the generic wrapper
    - print exact environment variables for manual use in flow:standalone-collector
related:
  - flow:process-wrapper
  - flow:standalone-collector
```
