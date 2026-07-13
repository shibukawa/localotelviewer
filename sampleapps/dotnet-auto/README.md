# .NET automatic instrumentation sample

This ASP.NET Core application has no OpenTelemetry NuGet packages, SDK setup,
or instrumentation code. `otelviewer process-dotnet` activates the official
OpenTelemetry .NET automatic instrumentation profiler and startup hook when it
launches the built application.

Automatic instrumentation emits ASP.NET Core HTTP server traces and metrics,
.NET runtime metrics, and `ILogger` records correlated with active HTTP spans.
Application-specific child spans and custom metrics are intentionally absent
because those require code-based instrumentation.

## Build and run through otelviewer

Install the .NET 8 SDK and build the sample first:

```sh
dotnet build sampleapps/dotnet-auto/dotnet-auto-sample.csproj
```

Then build `otelviewer` and launch the framework-dependent DLL from the
repository root:

```sh
./otelviewer process-dotnet --open --cwd sampleapps/dotnet-auto -- \
  dotnet bin/Debug/net8.0/dotnet-auto-sample.dll
```

On its first run, `process-dotnet` downloads the matching platform bundle into
an isolated temporary cache. The helper supports framework-dependent .NET
applications; self-contained and Native AOT executables require a different
instrumentation approach.

Generate telemetry from another terminal:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

Set `SAMPLE_PORT` to change the application port. Standard `OTEL_*` environment
variables configure the instrumentation; `otelviewer process-dotnet` supplies
its local OTLP/HTTP endpoint automatically.

## Container

The multi-stage image publishes the application and copies it together with `otelviewer` from `ghcr.io/shibukawa/localotelviewer:latest`:

```sh
docker build -t otelviewer-dotnet-sample .
docker run --rm -p 8080:8080 -p 19999:19999 otelviewer-dotnet-sample
```

The image entrypoint is `./otelviewer process-dotnet ... -- dotnet`, and its default command is `dotnet-auto-sample.dll`. The first start downloads the .NET automatic-instrumentation bundle into the container cache. Open the sample at `http://localhost:8080` and the viewer at `http://localhost:19999`.
