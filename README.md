# localotelviewer

[Japanese](README.ja.md)

A small, ephemeral OpenTelemetry viewer for local development. It is a single Go binary with an OTLP/HTTP receiver, bounded in-memory storage, a process wrapper, and an embedded browser UI.

> [!WARNING]
> `localotelviewer` is for local development and demonstrations only. It has no durable storage, high availability, production-grade authentication, or operational support. For production, use an appropriate managed observability service. If self-hosting is unavoidable, operate an OpenTelemetry Collector and telemetry backend with proper authentication, encryption, retention, backup, scaling, access controls, and on-call support.

## Install

### Homebrew (macOS)

```sh
brew install shibukawa/tap/localotelviewer
```

Homebrew ships the prebuilt binary as a cask, and Homebrew installs casks on macOS only. On Linux, use Nix, `go install`, the container image, or a release archive.

### Nix

Requires flakes (`nix-command` and `flakes` experimental features).

```sh
nix run github:shibukawa/localotelviewer -- process --open -- your-command
```

To install it into a profile instead:

```sh
nix profile install github:shibukawa/localotelviewer
```

### Go

```sh
go install github.com/shibukawa/localotelviewer@latest
```

### Build from source

The web UI build output is committed, so a checkout builds with the Go toolchain alone:

```sh
go build -o localotelviewer .
```

### Release archive

Prebuilt archives for macOS, Linux, and Windows on `amd64` and `arm64` are attached to every [release](https://github.com/shibukawa/localotelviewer/releases) along with `checksums.txt`.

## Run

```sh
localotelviewer process --open -- your-command
```

The wrapper sets these variables for the child process:

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:19999
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

If both variables are already defined for the `localotelviewer process*` command, the wrapper treats them as an explicit external collector configuration. It preserves their values, starts neither the local collection port nor the Web UI, and only runs the instrumented child process:

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=https://collector.example \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
localotelviewer process-java -- java -jar build/app.jar
```

To run the receiver independently:

```sh
localotelviewer serve --listen 127.0.0.1:4318 --open
```

The same address serves the UI and accepts OTLP/HTTP protobuf or JSON at `/v1/traces`, `/v1/logs`, and `/v1/metrics`. Telemetry is kept only in memory and discarded on exit.

### Embed in a Go program

The public `viewer` package starts the receiver and snapshot API in-process
without linking the standard Web UI into the application. Pass `127.0.0.1:0`
to select an available loopback port:

```go
server, err := viewer.New("127.0.0.1:0", 10_000)
if err != nil {
	return err
}
defer server.Shutdown(context.Background())

fmt.Println(server.URL())
stopMonitoring := server.MonitorProcess(child.Process.Pid)
defer stopMonitoring()
```

Import it as `github.com/shibukawa/localotelviewer/viewer`. Keep the returned
server alive for as long as telemetry should be accepted. To serve a UI from the
same address, pass `viewer.WithWebHandler(handler)` to `viewer.New`. The handler
receives paths not reserved for OTLP or `/api/snapshot`.

The standard UI is available from
`github.com/shibukawa/localotelviewer/viewer/webui`, so an embedding
application does not have to build the component itself:

```go
server, err := viewer.New("127.0.0.1:4318", 10_000, viewer.WithWebHandler(webui.Handler()))
```

The assets are a separate package on purpose: importing `viewer` alone links no
static files, and importing `viewer/webui` is the explicit choice to take them.
`webui.FS()` exposes the same tree for an application that prefers to wrap it.

This build renders the component with its defaults, which is correct wherever
the UI and the receiver share an address. An application that needs to override
a prop — `otlpEndpoint` in particular, when the receiver has an address of its
own — builds the component itself as described below.

To use an existing HTTP server instead of opening another listener, mount a
listener-independent handler:

```go
otelHandler := viewer.NewHandler(
	10_000,
	viewer.WithWebHandler(webui.Handler()),
)

mux.Handle("/observability/", http.StripPrefix("/observability", otelHandler))
stopMonitoring := otelHandler.MonitorProcess(child.Process.Pid)
defer stopMonitoring()
```

Use `/observability` as the OTLP base endpoint in this example; the handler
itself receives `/v1/traces`, `/v1/logs`, `/v1/metrics`, and `/api/snapshot`
after `StripPrefix`. The UI follows the prefix on its own: it references its
assets relatively and resolves the snapshot API against the served document, so
no path has to be named or rewritten by the host.

One handler may be mounted at several addresses, which share its store. That
lets the receiver keep a port of its own while the UI lives on a console:

```go
go (&http.Server{Handler: otelHandler}).Serve(receiverListener)
mux.Handle("/telemetry/", http.StripPrefix("/telemetry", otelHandler))
```

When the two are separated this way, tell the UI which address to display with
the `otlpEndpoint` prop described below; otherwise it names its own.

### Container image

Pushes to `main` and version tags build `linux/amd64` and `linux/arm64` images and publish them to `ghcr.io/shibukawa/localotelviewer`. Pull requests build the image without publishing it.

```sh
docker run --rm -p 4318:4318 ghcr.io/shibukawa/localotelviewer:latest
```

To include `localotelviewer` in an application image, use the published image as a named stage and copy only `/localotelviewer` into the application's final runtime stage. For example, a Python application can use:

```dockerfile
ARG OTELVIEWER_IMAGE=ghcr.io/shibukawa/localotelviewer:latest

FROM ${OTELVIEWER_IMAGE} AS localotelviewer

FROM python:3.13-slim AS application
WORKDIR /app
COPY requirements.txt app.py ./
RUN pip install --no-cache-dir -r requirements.txt

COPY --from=localotelviewer /localotelviewer ./localotelviewer

EXPOSE 8080 19999
ENTRYPOINT ["./localotelviewer", "process", "--listen", "0.0.0.0:19999", "--"]
CMD ["python", "app.py"]
```

Build and run the application image, publishing both the application port and the viewer port:

```sh
docker build -t my-app-with-localotelviewer .
docker run --rm -p 8080:8080 -p 19999:19999 my-app-with-localotelviewer
```

Open the application at `http://localhost:8080` and the viewer at `http://localhost:19999`. Replace the runtime stage, copied application files, and `CMD` for Go, Node.js, Java, or .NET. Use `process-python`, `process-node`, `process-java`, or `process-dotnet` instead of `process` when zero-code automatic instrumentation is required; complete examples are available under `sampleapps/`.

The image starts `serve --listen 0.0.0.0:4318` as a non-root user. The Go binary is built with `CGO_ENABLED=0`, `-trimpath`, and `-ldflags="-s -w"`, compressed with `upx --lzma`, and placed in a distroless runtime image. To build the same image locally:

```sh
docker build -t localotelviewer .
```

The distroless image is intended for the standalone receiver. It does not include a shell or the language runtimes required by the `process*` helpers.

### Language-aware process helpers

The specialized wrappers activate zero-code instrumentation and reuse a versioned temporary cache. They do not build the application or install its application dependencies.

```sh
localotelviewer process-java -- java -jar build/app.jar
localotelviewer process-python -- python app.py
localotelviewer process-node -- node app.js
localotelviewer process-dotnet -- dotnet build/app.dll
```

Use `--cwd`, `--service-name`, and `--offline` as needed. Java discovers Gradle or Maven project names, Python discovers `VIRTUAL_ENV`, `.venv`, `venv`, or `uv.lock`, Node.js reads `package.json`, and .NET reads a project file. On a cache miss the wrapper downloads only the runtime instrumentation.

For an environment without outbound network access, prepare instrumentation elsewhere and copy the output directory or file into it:

```sh
localotelviewer download java-agent --output opentelemetry-javaagent.jar
localotelviewer download python-instrumentation --venv .venv --output otel-python-wheels
localotelviewer download node-instrumentation --output otel-node
localotelviewer download dotnet-instrumentation --output otel-dotnet
```

Pass the copied artifact with `--agent`, `--instrumentation-cache`, or `--instrumentation` and add `--offline`.
Use `download dotnet-instrumentation --os linux --arch arm64 --libc musl --output otel-dotnet-linux` when preparing a bundle for a different container target; `download node-instrumentation --node-version` records the target Node.js version in its manifest.

### Go compile-time instrumentation

Go does not need a `localotelviewer`-specific language helper. [OpenTelemetry Go Compile-Time Instrumentation v1](https://opentelemetry.io/blog/2026/go-compile-time-instrumentation-v1/) can inject instrumentation into an application, its dependencies, and the standard library while the application is built, without source-code changes or a runtime agent. Install its `otelc` build wrapper, build the application, and run the resulting binary through the generic `process` command:

```sh
go install go.opentelemetry.io/otelc/tool/cmd/otelc@latest
otelc go build -o myapp .
localotelviewer process --open -- ./myapp
```

`localotelviewer` supplies the local OTLP/HTTP exporter settings at runtime, while `otelc` supplies the instrumentation at build time. The v1 release covers a focused set of libraries including `net/http`, `database/sql`, gRPC, and Redis, plus Go runtime metrics; check the [current supported-library list](https://opentelemetry.io/docs/zero-code/go/compile-time/supported-libraries/) before relying on zero-code coverage. Manual instrumentation can be combined with it for custom spans and domain-specific telemetry.

### Web UI development

The viewer UI is implemented with React, TypeScript, and Vite under `webui/`. Its production build is written to `viewer/webui/web/` and embedded by the `viewer/webui` package; importing `viewer` alone does not include these assets. The build uses a relative `base`, so the emitted `index.html` references `./assets/…` and works under any path prefix. Generate the production assets from the repository root:

The router-independent `OtelViewer` component can also be integrated into
another React application:

```tsx
import { OtelViewer } from "./OtelViewer";
import "./style.css";

export function TelemetryPane() {
  return (
    <OtelViewer
      otlpEndpoint="http://127.0.0.1:4318"
      initialView="activity"
      pollIntervalMs={2_000}
      theme="dark"
    />
  );
}
```

The component addresses two things, and they are separate props:

- `apiBase` is where the snapshot API is. It defaults to the directory of the
  current document, so a viewer served at `/telemetry/` reads
  `/telemetry/api/snapshot` and one served at the root behaves as before. Set it
  only when the API is genuinely on another host, and then use a same-origin
  proxy or explicitly configure CORS.
- `otlpEndpoint` is the address displayed and copied for exporter
  configuration. It defaults to `apiBase`, which is correct while the receiver
  and the UI share one listener. Set it when the receiver has an address of its
  own, so the page does not tell the developer to export to the UI.

`apiEndpoint` remains accepted as a deprecated alias for `apiBase`.
Pass `theme="dark"` or `theme="light"` to follow a parent application's theme;
`onThemeChange` receives requests from the viewer's theme toggle.

```sh
go generate
```

`go generate` runs `npm ci` followed by the Vite production build. Commit the generated `internal/viewer/web/` assets so a regular `go build` does not require Node.js.

## Sample applications

Run the commands below from the repository root. Build `localotelviewer` first:

```sh
go build -o localotelviewer .
```

Unless an explicit external collector is configured as described above, the `process` command starts the viewer on `127.0.0.1:19999` by default and automatically configures the child process's `OTEL_EXPORTER_OTLP_*` environment variables. Add `--open` to open the viewer in a browser. Use `--listen 127.0.0.1:0` to choose an available port instead. Press `Ctrl-C` to stop a sample.

### Go sample

Install Go 1.25 or later, then run:

```sh
localotelviewer process --open -- go run ./sampleapps/goapp
```

The application listens on `http://localhost:8080`. Send requests from another terminal to generate traces, logs, and metrics:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

The `/work` endpoint produces a demo-friendly checkout trace with roughly ten child spans, randomized latency and values, and an occasional downstream error. Use `error=false` to force success or `error=true` to force an error.

Set `SAMPLE_ADDR` before the wrapper command to use a different port:

```sh
SAMPLE_ADDR=:8081 localotelviewer process -- go run ./sampleapps/goapp
```

Go pprof is available at `http://localhost:8080/debug/pprof/`.

### Python sample (automatic instrumentation)

Install Python 3.11 or later, create a virtual environment, and install the sample dependencies:

```sh
cd sampleapps/python
python3 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
cd ../..
```

Run the Flask application through the Python helper. It finds `.venv` and activates the zero-code launcher; the application itself contains no OpenTelemetry SDK or instrumentation code.

```sh
localotelviewer process-python --cwd sampleapps/python --open -- python app.py
```

It listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown for the Go sample to generate automatically instrumented traces, logs, and metrics.

### Node.js sample (automatic instrumentation)

Install Node.js 18 or later. The dependency-free sample uses the built-in HTTP server and contains no OpenTelemetry code.

```sh
localotelviewer process-node --open --cwd sampleapps/node-auto -- node app.js
```

The first run downloads the zero-code instrumentation packages into an isolated temporary cache. The application listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown above.

### .NET sample (automatic instrumentation)

Install the .NET 8 SDK and build the sample before launching its framework-dependent DLL:

```sh
dotnet build sampleapps/dotnet-auto/dotnet-auto-sample.csproj
localotelviewer process-dotnet --open --cwd sampleapps/dotnet-auto -- \
  dotnet bin/Debug/net8.0/dotnet-auto-sample.dll
```

The first run downloads the official .NET automatic instrumentation bundle into an isolated temporary cache. The application contains no OpenTelemetry packages or setup and listens on `http://localhost:8080`.

### Java sample with automatic instrumentation

This dependency-free JDK HTTP server is instrumented entirely by the OpenTelemetry Java Agent. Install JDK 21 or later and build it first:

```sh
./sampleapps/java-auto/build.sh
localotelviewer process-java --cwd sampleapps/java-auto --open -- \
  java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

The first run downloads and caches the agent. The application listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown above. The application source contains no OpenTelemetry imports or setup.

### Micronaut Java sample on the JVM

Install Java 21 or later. A separate Gradle installation is not required because the sample includes the Gradle Wrapper.

```sh
localotelviewer process --cwd sampleapps/java --open -- ./gradlew run
```

The Java application also listens on `http://localhost:8080`. Generate telemetry from another terminal:

```sh
curl 'http://localhost:8080/work?iterations=250000'
curl 'http://localhost:8080/error'
```

See the sample README for optional JFR recording commands.

### Java sample as a GraalVM Native Image

Install a GraalVM JDK with `native-image` and build the image before launching it through the generic wrapper:

```sh
cd sampleapps/java
./gradlew nativeCompile
cd ../..
localotelviewer process --cwd sampleapps/java --open -- \
  build/native/nativeCompile/micronaut-otel-sample
```

See the [Go sample README](sampleapps/goapp/README.md), [Python sample README](sampleapps/python/README.md), [Node.js sample README](sampleapps/node-auto/README.md), [.NET sample README](sampleapps/dotnet-auto/README.md), [Java Agent sample README](sampleapps/java-auto/README.md), and [Micronaut Java sample README](sampleapps/java/README.md) for sample-specific configuration and profiling instructions.

## License

Copyright (C) 2026 渋川よしき. Dual-licensed under your choice of the
[GNU Affero General Public License v3.0 only](LICENSE-AGPL-3.0) or the
[Apache License 2.0](LICENSE-APACHE-2.0)
(`AGPL-3.0-only OR Apache-2.0`). See [LICENSE](LICENSE) for details.
