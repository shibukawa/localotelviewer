---
id: flow:process-dotnet
type: flow
title: .NET Process Helper
---
`localotelviewer process-dotnet` runs a previously built framework-dependent .NET application with automatic CLR instrumentation.

```yaml
command:
  shape: localotelviewer process-dotnet [--cwd dir] [--service-name name] [--instrumentation path] [--instrumentation-version version] -- command args...
  accepted_launchers:
    - dotnet application.dll
    - dotnet run --no-build
    - framework-dependent executable
prerequisites:
  - application build is already complete when the selected command requires an artifact
  - compatible .NET runtime is installed
steps:
  - id: detect-target
    action: detect operating system, architecture, libc where applicable, and .NET runtime model
  - id: select-instrumentation
    action: use --instrumentation, matching versioned cache, or flow:download-dotnet-instrumentation in that order
  - id: service-name
    action: use --service-name, inherited OTEL_SERVICE_NAME, project metadata, or application basename in that order
  - id: configure-runtime
    action: inject official CLR profiler, startup hook, dependency store, and OTEL_DOTNET_AUTO_HOME environment values for the selected bundle
  - id: run
    action: delegate viewer, exporter, child monitoring, signal, and exit behavior to flow:process-wrapper
project_metadata:
  - AssemblyName or PackageId from selected csproj
  - project directory basename
constraints:
  - never build or publish implicitly
  - cache bundles by instrumentation version, operating system, architecture, and libc
  - a cache miss may require network access; --instrumentation must run offline
  - warn or fail when .NET diagnostics or profiling is explicitly disabled
  - self-contained applications require build-time NuGet automatic instrumentation
  - Native AOT applications cannot use CLR profiler runtime injection and remain application-instrumented flow:process-wrapper targets
  - IIS and Windows Service registration remain outside child-process scope
related:
  - flow:process-wrapper
  - flow:download-dotnet-instrumentation
  - term:auto-instrumentation
```
