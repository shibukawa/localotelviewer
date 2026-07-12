# Micronaut OpenTelemetry sample

One Micronaut 4 application demonstrates telemetry from the Micronaut OpenTelemetry integration on both a JVM and a GraalVM Native Image. It targets Java 21 bytecode and can be built by newer GraalVM JDKs.

## Signals

- **Traces:** Micronaut HTTP server spans plus the `simulate-work` application span.
- **Metrics:** `sample.requests`, `sample.work.iterations`, `sample.requests.active`, and `sample.work.duration`.
- **Logs:** Logback records exported through the OpenTelemetry appender, correlated with the active trace and span.
- **Profiles:** JDK Flight Recorder recordings, including the custom `Sample CPU Work` event. Profiles are JFR files rather than OTLP Profiles because the OpenTelemetry Java SDK currently exposes stable traces, metrics, and logs, but not a stable Profiles SDK/exporter.

## Run on the JVM

Point the application at an OTLP/HTTP receiver and start it with JFR:

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
./run-jvm.sh
```

If JFR is not needed, use `./gradlew run`. The recording is written to `build/profiles/micronaut-jvm.jfr` when the process exits.

## Run as a GraalVM Native Image

Use a GraalVM JDK with `native-image` installed:

```sh
OTEL_EXPORTER_OTLP_ENDPOINT=http://localhost:4318 \
OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf \
./run-native.sh
```

The build includes `--enable-monitoring=jfr`; the recording is written to `build/profiles/micronaut-native.jfr` when the process exits. Native Image JFR contains fewer VM-internal events than HotSpot JFR, but the custom workload event is available on both. The build also enables shared Foreign Memory API arenas required by Netty 4.2 on GraalVM JDK 25.

## Generate telemetry

```sh
curl 'http://localhost:8080/work?iterations=250000'
curl 'http://localhost:8080/error'
```

Run several requests while JFR is recording to create visible CPU samples and custom events:

```sh
for i in 1 2 3 4 5; do
  curl -s 'http://localhost:8080/work?iterations=1000000'
done
```

Open a recording with JDK Mission Control, or inspect it from the command line:

```sh
jfr summary build/profiles/micronaut-jvm.jfr
jfr print --events com.example.otelviewer.WorkService\$WorkProfileEvent build/profiles/micronaut-jvm.jfr
```

Standard `OTEL_*` environment variables configure the Micronaut-managed OpenTelemetry SDK. Set a per-signal endpoint such as `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` when needed.
