# Auto-instrumented Python sample

This Flask application contains no OpenTelemetry SDK setup. The
`opentelemetry-instrument` launcher discovers the installed Flask, logging, and
system-metrics instrumentations and configures their SDK providers and OTLP
exporters from standard `OTEL_*` environment variables.

It emits HTTP server traces and metrics, Python process/runtime metrics, and
standard-library logging records. The logs are correlated with the active HTTP
span. Application-specific child spans and custom metrics are intentionally
absent: those require code-based instrumentation rather than zero-code
instrumentation.

## Run through otelviewer

Create a virtual environment and install the sample dependencies:

```sh
cd sampleapps/python
python3 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
cd ../..
```

Launch the application from the repository root. `otelviewer process-python`
discovers `.venv`, activates zero-code instrumentation, and supplies the
OTLP/HTTP endpoint and exporter settings to the child process.

```sh
./otelviewer process-python --cwd sampleapps/python --open -- python app.py
```

Generate telemetry from another terminal:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

Use `SAMPLE_ADDR=:8081` to change the listen address. To run against another
OTLP/HTTP receiver directly, set `OTEL_EXPORTER_OTLP_ENDPOINT`,
`OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`, and `OTEL_SERVICE_NAME`, then run
`opentelemetry-instrument python app.py` from this directory.
