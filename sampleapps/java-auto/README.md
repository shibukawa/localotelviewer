# Java Agent auto-instrumentation sample

This sample uses only JDK classes and has no OpenTelemetry API, SDK, exporter,
framework integration, Maven, or Gradle dependency. The OpenTelemetry Java Agent
is attached at JVM startup and instruments the JDK HTTP server from outside the
application.

The agent automatically emits HTTP server spans and metrics, JVM runtime
metrics, and `java.util.logging` records correlated with the active HTTP span.
Application-specific child spans and custom metrics are intentionally absent
because those require code-based instrumentation.

## Run through otelviewer

Install JDK 21 or later, build both binaries, then run from the repository root:

```sh
./sampleapps/java-auto/build.sh
./otelviewer process-java --cwd sampleapps/java-auto --open -- \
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

The application code is the same with or without telemetry. To demonstrate the
difference, start it without `-javaagent`:

```sh
cd sampleapps/java-auto
./build.sh
java --add-modules jdk.httpserver -jar build/java-auto-sample.jar
```

Set `SAMPLE_PORT` to change the application port. Standard `OTEL_*` environment
variables configure the agent; `otelviewer process` supplies its local OTLP/HTTP
endpoint automatically.
