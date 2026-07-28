'use strict';

const http = require('node:http');
const { performance } = require('node:perf_hooks');

const demoStages = ['catalog', 'inventory', 'pricing', 'payment', 'notification'];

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

async function handleRequest(request, response) {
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
      const orderId = `ord-${randomInt(100_000, 999_999)}`;
      const forceError = url.searchParams.get('error');
      const shouldFail = forceError === 'true' || (forceError === null && Math.random() < 0.12);
      const failureStage = shouldFail ? demoStages[randomInt(demoStages.length - 2, demoStages.length - 1)] : null;
      const stages = [];
      try {
        for (const stage of demoStages) {
          const baseUrl = `http://${request.headers.host}`;
          stages.push(await requestStage(baseUrl, stage, stage === failureStage));
        }
        const elapsedMs = Number((performance.now() - started).toFixed(3));
        const result = cpuWork(iterations + randomInt(1, 500));
        console.info('checkout completed', { order_id: orderId, stages: stages.length, result, elapsed_ms: elapsedMs });
        send(response, 200, JSON.stringify({ orderId, iterations, result, elapsedMs, stages }) + '\n');
      } catch (error) {
        console.error('checkout failed', { order_id: orderId, failed_stage: failureStage, error: error.message });
        send(response, 500, JSON.stringify({ orderId, error: error.message, completedStages: stages.length }) + '\n');
      }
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
      if (url.pathname.startsWith('/internal/')) {
        const stage = url.pathname.slice('/internal/'.length);
        const latencyMs = randomInt(8, 42);
        await new Promise((resolve) => setTimeout(resolve, latencyMs));
        if (url.searchParams.get('fail') === 'true') {
          console.error('internal stage rejected checkout', { stage, latency_ms: latencyMs });
          send(response, 503, JSON.stringify({ stage, error: 'temporary downstream rejection' }) + '\n');
          break;
        }
        const value = Number((20 + Math.random() * 480).toFixed(2));
        console.info('internal stage completed', { stage, latency_ms: latencyMs, value });
        send(response, 200, JSON.stringify({ stage, latencyMs, value }) + '\n');
        break;
      }
      send(response, 404, JSON.stringify({ error: 'not found' }) + '\n');
  }
}

function requestStage(baseUrl, stage, fail) {
  const target = `${baseUrl}/internal/${stage}?fail=${fail}`;
  return new Promise((resolve, reject) => {
    http.get(target, (stageResponse) => {
      let body = '';
      stageResponse.setEncoding('utf8');
      stageResponse.on('data', (chunk) => { body += chunk; });
      stageResponse.on('end', () => {
        if ((stageResponse.statusCode ?? 500) >= 400) {
          reject(new Error(`${stage} returned HTTP ${stageResponse.statusCode}`));
          return;
        }
        resolve(JSON.parse(body));
      });
    }).on('error', reject);
  });
}

function randomInt(minimum, maximum) {
  return Math.floor(Math.random() * (maximum - minimum + 1)) + minimum;
}

function createServer() {
  return http.createServer((request, response) => {
    handleRequest(request, response).catch((error) => {
      console.error('unhandled request failure', error);
      if (!response.headersSent) {
        send(response, 500, JSON.stringify({ error: error.message }) + '\n');
      } else {
        response.end();
      }
    });
  });
}

if (require.main === module) {
  const port = Number.parseInt(process.env.SAMPLE_PORT ?? '8080', 10);
  const server = createServer();
  server.listen(port, '0.0.0.0', () => {
    console.info(`Node.js auto-instrumentation sample listening on http://localhost:${port}`);
  });
}

module.exports = { cpuWork, createServer, requestedIterations };
