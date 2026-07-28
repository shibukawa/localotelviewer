'use strict';

const assert = require('node:assert/strict');
const { after, before, test } = require('node:test');
const { cpuWork, createServer, requestedIterations } = require('./app');

let baseUrl;
let server;

before(async () => {
  server = createServer();
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  baseUrl = `http://127.0.0.1:${server.address().port}`;
});

after(async () => {
  await new Promise((resolve, reject) => server.close((error) => error ? reject(error) : resolve()));
});

test('cpuWork is deterministic', () => {
  assert.equal(cpuWork(10), 1395);
});

test('iterations are parsed and clamped', () => {
  assert.equal(requestedIterations(new URL('http://localhost/work')), 25_000);
  assert.equal(requestedIterations(new URL('http://localhost/work?iterations=0')), 1);
  assert.equal(requestedIterations(new URL('http://localhost/work?iterations=20000000')), 10_000_000);
  assert.equal(requestedIterations(new URL('http://localhost/work?iterations=nope')), 25_000);
});

test('sample routes respond with expected statuses and work result', async () => {
  assert.equal((await fetch(`${baseUrl}/`)).status, 200);
  assert.equal((await fetch(`${baseUrl}/healthz`)).status, 204);
  assert.equal((await fetch(`${baseUrl}/error`)).status, 500);

  const response = await fetch(`${baseUrl}/work?iterations=10&error=false`);
  assert.equal(response.status, 200);
  const body = await response.json();
  assert.equal(body.iterations, 10);
  assert.equal(body.stages.length, 5);
  assert.match(body.orderId, /^ord-/);

  const failureResponse = await fetch(`${baseUrl}/work?iterations=10&error=true`);
  assert.equal(failureResponse.status, 500);
  const failure = await failureResponse.json();
  assert.ok(failure.completedStages >= 3);
});
