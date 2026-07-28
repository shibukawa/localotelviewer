---
id: flow:download-java-agent
type: flow
title: Java Agent Download
---
`localotelviewer download java-agent` prefetches an OpenTelemetry Java agent for cached or explicitly transported offline use.

```yaml
command:
  shape: localotelviewer download java-agent [--version version] [--output file]
behavior:
  default_output: populate the same versioned OS temporary cache used by flow:process-java
  explicit_output: write a portable jar at --output for copying into a container or isolated environment
  existing_file: reuse a valid matching artifact without downloading
consumer:
  cached: localotelviewer process-java --agent-version <version> -- command
  portable: localotelviewer process-java --agent <file> -- command
constraints:
  - download command performs no application build or launch
  - report the resolved version and absolute artifact path
  - process-java with --agent must not require network access
related:
  - flow:process-java
  - term:auto-instrumentation
```
