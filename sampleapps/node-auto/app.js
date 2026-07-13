'use strict';

const http = require('node:http');
const { performance } = require('node:perf_hooks');

function cpuWork(iterations) {
  let value = 0;
  for (let index = 0; index < iterations; index += 1) {
    value = (value + index * 31) % 1_000_003;
  }
  return value;
}

function requestedIterations(url) {
  const value = Number.parseInt(url.searchParams.get('iterations') ?? '25000', 10);
  if (!Number.isFinite(value)) {
    return 25_000;
  }
  return Math.max(1, Math.min(value, 10_000_000));
}

function send(response, status, body, contentType = 'application/json; charset=utf-8') {
  response.writeHead(status, { 'content-type': contentType });
  response.end(body);
}

function handleRequest(request, response) {
  const url = new URL(request.url, 'http://localhost');

  if (request.method !== 'GET') {
    send(response, 405, JSON.stringify({ error: 'method not allowed' }) + '\n');
    return;
  }

  switch (url.pathname) {
    case '/':
      console.info('index requested');
      send(response, 200, 'otelviewer Node.js auto-instrumentation sample: try /work or /error\n', 'text/plain; charset=utf-8');
      break;
    case '/work': {
      const iterations = requestedIterations(url);
      const started = performance.now();
      const result = cpuWork(iterations);
      console.info('work completed', {
        iterations,
        result,
        elapsed_ms: Number((performance.now() - started).toFixed(3)),
      });
      send(response, 200, JSON.stringify({ iterations, result }) + '\n');
      break;
    }
    case '/error':
      console.error('request failed intentionally');
      send(response, 500, JSON.stringify({ error: 'intentional sample failure' }) + '\n');
      break;
    case '/healthz':
      response.writeHead(204);
      response.end();
      break;
    default:
      send(response, 404, JSON.stringify({ error: 'not found' }) + '\n');
  }
}

function createServer() {
  return http.createServer(handleRequest);
}

if (require.main === module) {
  const port = Number.parseInt(process.env.SAMPLE_PORT ?? '8080', 10);
  const server = createServer();
  server.listen(port, '0.0.0.0', () => {
    console.info(`Node.js auto-instrumentation sample listening on http://localhost:${port}`);
  });
}

module.exports = { cpuWork, createServer, requestedIterations };
