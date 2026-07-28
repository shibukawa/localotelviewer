---
id: flow:process-node
type: flow
title: Node.js Process Helper
---
`localotelviewer process-node` runs a prepared Node.js application with the OpenTelemetry zero-code registration module preloaded.

```yaml
command:
  shape: localotelviewer process-node [--cwd dir] [--service-name name] [--instrumentation path] [--instrumentation-version version] -- command args...
  accepted_launchers:
    - node
    - npm or npx
    - pnpm
    - yarn
prerequisites:
  - application dependencies and build output are already prepared
  - compatible Node.js runtime is installed
steps:
  - id: select-instrumentation
    action: use --instrumentation, matching cache, installed project package, or flow:download-node-instrumentation in that order
  - id: service-name
    action: use --service-name, inherited OTEL_SERVICE_NAME, package.json name, or project directory basename in that order
  - id: configure-runtime
    action: append --require <absolute-register-module> to inherited NODE_OPTIONS
  - id: run
    action: delegate viewer, exporter, child monitoring, signal, and exit behavior to flow:process-wrapper
constraints:
  - never modify package.json or a project lock file
  - never install application dependencies or run build scripts implicitly
  - isolated cache must contain @opentelemetry/api and @opentelemetry/auto-instrumentations-node with transitive dependencies
  - preserve inherited NODE_OPTIONS entries
  - a cache miss may require network access; --instrumentation must run offline
  - browser JavaScript instrumentation remains outside process-node scope
examples:
  - localotelviewer process-node -- node app.js
  - localotelviewer process-node -- npm start
related:
  - flow:process-wrapper
  - flow:download-node-instrumentation
  - term:auto-instrumentation
```
