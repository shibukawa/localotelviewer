# localotelviewer

[Japanese](README.ja.md)

A small, ephemeral OpenTelemetry viewer for local development. It is a single Go binary with an OTLP/HTTP receiver, bounded in-memory storage, a process wrapper, and an embedded browser UI.

## Build and run

```sh
go build -o otelviewer .
./otelviewer process --open -- your-command
```

The wrapper sets these variables for the child process:

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:19999
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

If both variables are already defined for the `otelviewer process*` command, the wrapper treats them as an explicit external collector configuration. It preserves their values, starts neither the local collection port nor the Web UI, and only runs the instrumented child process:

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=https://collector.example \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
./otelviewer process-java -- java -jar build/app.jar
```

To run the receiver independently:

```sh
./otelviewer serve --listen 127.0.0.1:4318 --open
```

The same address serves the UI and accepts OTLP/HTTP protobuf or JSON at `/v1/traces`, `/v1/logs`, and `/v1/metrics`. Telemetry is kept only in memory and discarded on exit.

### Container image

Pushes to `main` and version tags build `linux/amd64` and `linux/arm64` images and publish them to `ghcr.io/shibukawa/localotelviewer`. Pull requests build the image without publishing it.

```sh
docker run --rm -p 4318:4318 ghcr.io/shibukawa/localotelviewer:latest
```

The image starts `serve --listen 0.0.0.0:4318` as a non-root user. The Go binary is built with `CGO_ENABLED=0`, `-trimpath`, and `-ldflags="-s -w"`, compressed with `upx --lzma`, and placed in a distroless runtime image. To build the same image locally:

```sh
docker build -t localotelviewer .
```

The distroless image is intended for the standalone receiver. It does not include a shell or the language runtimes required by the `process*` helpers.

### Language-aware process helpers

The specialized wrappers activate zero-code instrumentation and reuse a versioned temporary cache. They do not build the application or install its application dependencies.

```sh
./otelviewer process-java -- java -jar build/app.jar
./otelviewer process-python -- python app.py
./otelviewer process-node -- node app.js
./otelviewer process-dotnet -- dotnet build/app.dll
```

Use `--cwd`, `--service-name`, and `--offline` as needed. Java discovers Gradle or Maven project names, Python discovers `VIRTUAL_ENV`, `.venv`, `venv`, or `uv.lock`, Node.js reads `package.json`, and .NET reads a project file. On a cache miss the wrapper downloads only the runtime instrumentation.

For an environment without outbound network access, prepare instrumentation elsewhere and copy the output directory or file into it:

```sh
./otelviewer download java-agent --output opentelemetry-javaagent.jar
./otelviewer download python-instrumentation --venv .venv --output otel-python-wheels
./otelviewer download node-instrumentation --output otel-node
./otelviewer download dotnet-instrumentation --output otel-dotnet
```

Pass the copied artifact with `--agent`, `--instrumentation-cache`, or `--instrumentation` and add `--offline`.
Use `download dotnet-instrumentation --os linux --arch arm64 --libc musl --output otel-dotnet-linux` when preparing a bundle for a different container target; `download node-instrumentation --node-version` records the target Node.js version in its manifest.

### Web UI development

The viewer UI is implemented with React, TypeScript, and Vite under `webui/`. Its production build is written to `internal/viewer/web/` and embedded in the Go binary. Generate the production assets from the repository root:

```sh
go generate
```

`go generate` runs `npm ci` followed by the Vite production build. Commit the generated `internal/viewer/web/` assets so a regular `go build` does not require Node.js.

## Sample applications

Run the commands below from the repository root. Build `otelviewer` first:

```sh
go build -o otelviewer .
```

Unless an explicit external collector is configured as described above, the `process` command starts the viewer on `127.0.0.1:19999` by default and automatically configures the child process's `OTEL_EXPORTER_OTLP_*` environment variables. Add `--open` to open the viewer in a browser. Use `--listen 127.0.0.1:0` to choose an available port instead. Press `Ctrl-C` to stop a sample.

### Go sample

Install Go 1.25 or later, then run:

```sh
./otelviewer process --open -- go run ./sampleapps/goapp
```

The application listens on `http://localhost:8080`. Send requests from another terminal to generate traces, logs, and metrics:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

Set `SAMPLE_ADDR` before the wrapper command to use a different port:

```sh
SAMPLE_ADDR=:8081 ./otelviewer process -- go run ./sampleapps/goapp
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
./otelviewer process-python --cwd sampleapps/python --open -- python app.py
```

It listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown for the Go sample to generate automatically instrumented traces, logs, and metrics.

### Node.js sample (automatic instrumentation)

Install Node.js 18 or later. The dependency-free sample uses the built-in HTTP server and contains no OpenTelemetry code.

```sh
./otelviewer process-node --open --cwd sampleapps/node-auto -- node app.js
```

The first run downloads the zero-code instrumentation packages into an isolated temporary cache. The application listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown above.

### .NET sample (automatic instrumentation)

Install the .NET 8 SDK and build the sample before launching its framework-dependent DLL:

```sh
dotnet build sampleapps/dotnet-auto/dotnet-auto-sample.csproj
./otelviewer process-dotnet --open --cwd sampleapps/dotnet-auto -- \
  dotnet bin/Debug/net8.0/dotnet-auto-sample.dll
```

The first run downloads the official .NET automatic instrumentation bundle into an isolated temporary cache. The application contains no OpenTelemetry packages or setup and listens on `http://localhost:8080`.

### Java sample with automatic instrumentation

This dependency-free JDK HTTP server is instrumented entirely by the OpenTelemetry Java Agent. Install JDK 21 or later and build it first:

```sh
./sampleapps/java-auto/build.sh
./otelviewer process-java --cwd sampleapps/java-auto --open -- \
  java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

The first run downloads and caches the agent. The application listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown above. The application source contains no OpenTelemetry imports or setup.

### Micronaut Java sample on the JVM

Install Java 21 or later. A separate Gradle installation is not required because the sample includes the Gradle Wrapper.

```sh
./otelviewer process --cwd sampleapps/java --open -- ./gradlew run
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
./otelviewer process --cwd sampleapps/java --open -- \
  build/native/nativeCompile/micronaut-otel-sample
```

See the [Go sample README](sampleapps/goapp/README.md), [Python sample README](sampleapps/python/README.md), [Node.js sample README](sampleapps/node-auto/README.md), [.NET sample README](sampleapps/dotnet-auto/README.md), [Java Agent sample README](sampleapps/java-auto/README.md), and [Micronaut Java sample README](sampleapps/java/README.md) for sample-specific configuration and profiling instructions.

## License

Copyright (C) 2026 渋川よしき. Licensed under the [GNU Affero General Public License v3.0 only](LICENSE) (`AGPL-3.0-only`).
