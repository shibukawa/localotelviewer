# Node.js automatic instrumentation sample

This dependency-free application uses the built-in Node.js HTTP server and has
no OpenTelemetry imports, SDK setup, or instrumentation packages. `otelviewer
process-node` preloads the OpenTelemetry Node.js zero-code registration module
before the application starts.

Automatic instrumentation emits HTTP server traces and metrics. The sample's
`console` records remain visible in the terminal; application-specific child
spans and custom metrics are intentionally absent because those require
code-based instrumentation.

## Run through otelviewer

Install Node.js 18 or later and build `otelviewer`. From the repository root:

```sh
./otelviewer process-node --open --cwd sampleapps/node-auto -- node app.js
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

Set `SAMPLE_PORT` to change the application port. Standard `OTEL_*` environment
variables configure the instrumentation; `otelviewer process-node` supplies its
local OTLP/HTTP endpoint automatically.

Run the tests without installing dependencies:

```sh
cd sampleapps/node-auto
npm test
```
