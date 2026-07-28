# Auto-instrumented Python sample

This Flask application contains no OpenTelemetry SDK setup. The
`opentelemetry-instrument` launcher discovers the installed Flask, logging, and
system-metrics instrumentations and configures their SDK providers and OTLP
exporters from standard `OTEL_*` environment variables.

It emits HTTP server traces and metrics, Python process/runtime metrics, and
standard-library logging records. `/work` makes five internally instrumented
HTTP calls, producing about ten client/server child spans with randomized
latencies and values without manual tracing code.

## Run through localotelviewer

Create a virtual environment and install the sample dependencies:

```sh
cd sampleapps/python
python3 -m venv .venv
. .venv/bin/activate
python -m pip install -r requirements.txt
cd ../..
```

Launch the application from the repository root. `localotelviewer process-python`
discovers `.venv`, activates zero-code instrumentation, and supplies the
OTLP/HTTP endpoint and exporter settings to the child process.

```sh
localotelviewer process-python --cwd sampleapps/python --open -- python app.py
```

Generate telemetry from another terminal:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

`/work` fails at a random downstream stage on roughly 12% of requests. Add `error=false` for a guaranteed successful trace or `error=true` to force an error trace.

Use `SAMPLE_ADDR=:8081` to change the listen address. To run against another
OTLP/HTTP receiver directly, set `OTEL_EXPORTER_OTLP_ENDPOINT`,
`OTEL_EXPORTER_OTLP_PROTOCOL=http/protobuf`, and `OTEL_SERVICE_NAME`, then run
`opentelemetry-instrument python app.py` from this directory.

## Container

The multi-stage image installs the application and instrumentation into a virtual environment and copies `localotelviewer` from `ghcr.io/shibukawa/localotelviewer:latest`:

```sh
docker build -t localotelviewer-python-sample .
docker run --rm -p 8080:8080 -p 19999:19999 localotelviewer-python-sample
```

The image entrypoint is `./localotelviewer process-python ... -- python`, and its default command is `app.py`. Open the sample at `http://localhost:8080` and the viewer at `http://localhost:19999`.
