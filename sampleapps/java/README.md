# Micronaut OpenTelemetry sample

One Micronaut 4 application demonstrates telemetry from the Micronaut OpenTelemetry integration on both a JVM and a GraalVM Native Image. It targets Java 21 bytecode and can be built by newer GraalVM JDKs.

## Signals

- **Traces:** Micronaut HTTP server spans plus a ten-stage checkout workflow with randomized attributes and latency.
- **Metrics:** `sample.requests`, `sample.work.iterations`, `sample.requests.active`, and `sample.work.duration`.
- **Logs:** Logback records exported through the OpenTelemetry appender, correlated with the active trace and span.
- **Profiles:** JDK Flight Recorder recordings, including the custom `Sample CPU Work` event. Profiles are JFR files rather than OTLP Profiles because the OpenTelemetry Java SDK currently exposes stable traces, metrics, and logs, but not a stable Profiles SDK/exporter.

## Run on the JVM

From the repository root, start the application through `localotelviewer` with JFR enabled:

```sh
mkdir -p sampleapps/java/build/profiles
JAVA_TOOL_OPTIONS="-XX:StartFlightRecording=filename=build/profiles/micronaut-jvm.jfr,settings=profile,dumponexit=true" \
  localotelviewer process --cwd sampleapps/java --open -- ./gradlew run
```

If JFR is not needed, omit `JAVA_TOOL_OPTIONS`. The recording is written to `sampleapps/java/build/profiles/micronaut-jvm.jfr` when the process exits.

## Run as a GraalVM Native Image

Use a GraalVM JDK with `native-image` installed. Build the native image first, then launch the executable directly through `localotelviewer`:

```sh
./sampleapps/java/gradlew -p sampleapps/java nativeCompile
mkdir -p sampleapps/java/build/profiles
localotelviewer process --cwd sampleapps/java --open -- \
  build/native/nativeCompile/micronaut-otel-sample \
  -XX:StartFlightRecording=filename=build/profiles/micronaut-native.jfr,settings=profile,dumponexit=true
```

The build includes `--enable-monitoring=jfr`; the recording is written to `sampleapps/java/build/profiles/micronaut-native.jfr` when the process exits. Native Image JFR contains fewer VM-internal events than HotSpot JFR, but the custom workload event is available on both. The build also enables shared Foreign Memory API arenas required by Netty 4.2 on GraalVM JDK 25.

## Generate telemetry

```sh
curl 'http://localhost:8080/work?iterations=250000'
curl 'http://localhost:8080/error'
```

`/work` fails at a random workflow stage on roughly 12% of requests. Add `error=false` for a guaranteed successful trace or `error=true` to force an error trace.

Run several requests while JFR is recording to create visible CPU samples and custom events:

```sh
for i in 1 2 3 4 5; do
  curl -s 'http://localhost:8080/work?iterations=1000000'
done
```

Open a recording with JDK Mission Control, or inspect it from the command line:

```sh
jfr summary build/profiles/micronaut-jvm.jfr
jfr print --events com.example.localotelviewer.WorkService\$WorkProfileEvent build/profiles/micronaut-jvm.jfr
```

Standard `OTEL_*` environment variables configure the Micronaut-managed OpenTelemetry SDK. Set a per-signal endpoint such as `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` when needed.

## Container

The multi-stage image creates the Gradle application distribution and copies it together with `localotelviewer` from `ghcr.io/shibukawa/localotelviewer:latest`:

```sh
docker build -t localotelviewer-micronaut-sample .
docker run --rm -p 8080:8080 -p 19999:19999 localotelviewer-micronaut-sample
```

The image entrypoint is `./localotelviewer process ... --`, and its default command is the built Micronaut launcher. Open the sample at `http://localhost:8080` and the viewer at `http://localhost:19999`.
