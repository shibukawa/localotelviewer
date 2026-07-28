# Java Agent auto-instrumentation sample

This sample uses only JDK classes and has no OpenTelemetry API, SDK, exporter,
framework integration, Maven, or Gradle dependency. The OpenTelemetry Java Agent
is attached at JVM startup and instruments the JDK HTTP server from outside the
application.

The agent automatically emits HTTP server spans and metrics, JVM runtime
metrics, and `java.util.logging` records correlated with the active HTTP span.
`/work` makes five instrumented JDK HTTP client calls back into the application,
producing about ten client/server child spans with randomized latencies and values.

## Run through localotelviewer

Install JDK 21 or later, build both binaries, then run from the repository root:

```sh
./sampleapps/java-auto/build.sh
localotelviewer process-java --cwd sampleapps/java-auto --open -- \
  java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

On its first run, `process-java` downloads OpenTelemetry Java Agent 2.29.0 into
its temporary cache. Use `--agent-version` to test another release or
`download java-agent` plus `--agent` in an offline environment.

Generate telemetry from another terminal:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

`/work` fails at a random downstream stage on roughly 12% of requests. Add `error=false` for a guaranteed successful trace or `error=true` to force an error trace.

The application code is the same with or without telemetry. To demonstrate the
difference, start it without `-javaagent`:

```sh
cd sampleapps/java-auto
./build.sh
java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

Set `SAMPLE_PORT` to change the application port. Standard `OTEL_*` environment
variables configure the agent; `localotelviewer process` supplies its local OTLP/HTTP
endpoint automatically.

## Container

The multi-stage image compiles the application JAR and copies it together with `localotelviewer` from `ghcr.io/shibukawa/localotelviewer:latest`:

```sh
docker build -t localotelviewer-java-sample .
docker run --rm -p 8080:8080 -p 19999:19999 localotelviewer-java-sample
```

The image entrypoint is `./localotelviewer process-java ... -- java --add-modules jdk.httpserver -jar`, and its default command is `java-auto-sample.jar`. The first start downloads the Java agent into the container cache. Open the sample at `http://localhost:8080` and the viewer at `http://localhost:19999`.
