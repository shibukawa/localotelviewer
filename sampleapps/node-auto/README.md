# Node.js automatic instrumentation sample

This dependency-free application uses the built-in Node.js HTTP server and has
no OpenTelemetry imports, SDK setup, or instrumentation packages. `localotelviewer
process-node` preloads the OpenTelemetry Node.js zero-code registration module
before the application starts.

Automatic instrumentation emits HTTP server traces and metrics. `/work` makes
five internally instrumented HTTP calls, producing about ten client/server
child spans with randomized latencies and values. The sample's `console`
records remain visible in the terminal and are correlated when supported by
the installed instrumentation.

## Run through localotelviewer

Install Node.js 18 or later and build `localotelviewer`. From the repository root:

```sh
localotelviewer process-node --open --cwd sampleapps/node-auto -- node app.js
```

On its first run, `process-node` downloads the OpenTelemetry instrumentation
packages into an isolated temporary cache. It does not modify this sample's
`package.json` or create a local `node_modules` directory.

Generate telemetry from another terminal:

```sh
curl http://localhost:8080/
curl 'http://localhost:8080/work?iterations=500000'
curl http://localhost:8080/error
```

`/work` fails at a random downstream stage on roughly 12% of requests. Add `error=false` for a guaranteed successful trace or `error=true` to force an error trace.

Set `SAMPLE_PORT` to change the application port. Standard `OTEL_*` environment
variables configure the instrumentation; `localotelviewer process-node` supplies its
local OTLP/HTTP endpoint automatically.

Run the tests without installing dependencies:

```sh
cd sampleapps/node-auto
npm test
```

## Container

The multi-stage image tests the application and copies it together with `localotelviewer` from `ghcr.io/shibukawa/localotelviewer:latest`:

```sh
docker build -t localotelviewer-node-sample .
docker run --rm -p 8080:8080 -p 19999:19999 localotelviewer-node-sample
```

The image entrypoint is `./localotelviewer process-node ... -- node`, and its default command is `app.js`. The first start downloads the Node.js instrumentation into the container cache. Open the sample at `http://localhost:8080` and the viewer at `http://localhost:19999`.
