---
id: requirement:child-process-health
type: requirement
title: Child Process Health
---
Process wrapper should sample lightweight operating-system health indicators for the launched child process and expose them in ui:web-viewer Overview.

```yaml
scope:
  mode: flow:process-wrapper
  process: launched child
indicators:
  required:
    - cpu_usage
    - memory_usage
  optional:
    - thread_count
    - open_file_count
    - io_counters
collection:
  library: gopsutil
  lifecycle: start after child launch and stop when child exits
  updates: periodic
  failure: omit unavailable indicator without failing child or viewer
```
