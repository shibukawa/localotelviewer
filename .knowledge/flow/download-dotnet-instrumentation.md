---
id: flow:download-dotnet-instrumentation
type: flow
title: .NET Instrumentation Download
---
`localotelviewer download dotnet-instrumentation` prepares a platform-specific automatic instrumentation bundle for cached or offline use.

```yaml
command:
  shape: localotelviewer download dotnet-instrumentation [--version version] [--os os] [--arch arch] [--libc libc] [--output dir]
behavior:
  default_target: current operating system, architecture, and libc
  default_output: populate the same versioned platform cache used by flow:process-dotnet
  explicit_output: create a portable extracted bundle and manifest for the requested target
consumer:
  cached: localotelviewer process-dotnet --instrumentation-version <version> -- command
  portable: localotelviewer process-dotnet --instrumentation <dir> -- command
constraints:
  - download command performs no application build, system registration, or launch
  - bundle must include the native profiler, startup hook, managed dependencies, and target metadata
  - reject a bundle incompatible with the runtime operating system, architecture, or libc
  - process-dotnet with --instrumentation must not require network access
related:
  - flow:process-dotnet
  - term:auto-instrumentation
```
