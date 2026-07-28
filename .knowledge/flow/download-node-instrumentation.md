---
id: flow:download-node-instrumentation
type: flow
title: Node.js Instrumentation Download
---
`localotelviewer download node-instrumentation` prepares an isolated Node.js zero-code package tree for cached or offline use.

```yaml
command:
  shape: localotelviewer download node-instrumentation [--version version] [--node-version version] [--output dir]
behavior:
  default_output: populate the cache used by flow:process-node
  explicit_output: create a portable package tree containing registration module and dependencies
  project_files: never read or modify project package manifest or lock files for installation
consumer:
  cached: localotelviewer process-node --instrumentation-version <version> -- command
  portable: localotelviewer process-node --instrumentation <dir> -- command
constraints:
  - download command performs no application install, build, or launch
  - manifest records instrumentation package versions and compatible Node.js runtime range
  - reject an incomplete or runtime-incompatible package tree before child launch
  - process-node with --instrumentation must not require network access
related:
  - flow:process-node
  - term:auto-instrumentation
```
