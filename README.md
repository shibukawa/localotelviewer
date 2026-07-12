# localotelviewer

[Japanese](README.ja.md)

A small, ephemeral OpenTelemetry viewer for local development. It is a single Go binary with an OTLP/HTTP receiver, bounded in-memory storage, a process wrapper, and an embedded browser UI.

## Build and run

```sh
go build -o otelviewer .
./otelviewer process --listen 127.0.0.1:0 --open -- your-command
```

The wrapper sets these variables for the child process:

```text
OTEL_EXPORTER_OTLP_ENDPOINT=http://127.0.0.1:<port>
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf
```

To run the receiver independently:

```sh
./otelviewer serve --listen 127.0.0.1:4318 --open
```

The same address serves the UI and accepts OTLP/HTTP protobuf or JSON at `/v1/traces`, `/v1/logs`, and `/v1/metrics`. Telemetry is kept only in memory and discarded on exit.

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

The `process` command starts the viewer on an available port and automatically configures the child process's `OTEL_EXPORTER_OTLP_*` environment variables. Add `--open` to open the viewer in a browser. Press `Ctrl-C` to stop a sample.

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

Run the Flask application through the OpenTelemetry zero-code launcher. The application itself contains no OpenTelemetry SDK or instrumentation code.

```sh
./otelviewer process --open -- sh -c \
  'cd sampleapps/python && .venv/bin/opentelemetry-instrument .venv/bin/python app.py'
```

It listens on `http://localhost:8080`; use the same `/`, `/work`, and `/error` requests shown for the Go sample to generate automatically instrumented traces, logs, and metrics.

### Java sample on the JVM

Install Java 21 or later. A separate Gradle installation is not required because the sample includes the Gradle Wrapper.

```sh
./otelviewer process --open -- sh -c 'cd sampleapps/java && ./run-jvm.sh'
```

The Java application also listens on `http://localhost:8080`. Generate telemetry from another terminal:

```sh
curl 'http://localhost:8080/work?iterations=250000'
curl 'http://localhost:8080/error'
```

When the application exits, its JFR recording is written to `sampleapps/java/build/profiles/micronaut-jvm.jfr`. To run without JFR, wrap the Gradle `run` task directly:

```sh
./otelviewer process -- sh -c 'cd sampleapps/java && ./gradlew run'
```

### Java sample as a GraalVM Native Image

Install a GraalVM JDK with `native-image`, then run the following command. The initial Native Image build may take some time.

```sh
./otelviewer process --open -- sh -c 'cd sampleapps/java && ./run-native.sh'
```

When the application exits, its JFR recording is written to `sampleapps/java/build/profiles/micronaut-native.jfr`. See the [Go sample README](sampleapps/goapp/README.md), [Python sample README](sampleapps/python/README.md), and [Java sample README](sampleapps/java/README.md) for sample-specific configuration and profiling instructions.
