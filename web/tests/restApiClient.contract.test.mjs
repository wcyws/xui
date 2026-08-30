import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  appType: 'custom',
});

try {
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts?contract-test');
  const timestamp = '2026-08-31T01:02:03.000Z';
  const calls = [];

  const row = (id, alias, host, sshPort, credentialId) => ({
    id,
    alias,
    host,
    ssh_port: sshPort,
    credential_id: credentialId,
    created_at: timestamp,
    updated_at: timestamp,
    online: false,
    health: 'offline',
    region: 'forbidden',
  });

  const setFetch = (body, status = 200, networkFailure = false) => {
    calls.length = 0;
    globalThis.fetch = async (...args) => {
      calls.push(args);
      if (networkFailure) throw new TypeError('socket unreachable');
      return new Response(
        typeof body === 'string' ? body : JSON.stringify(body),
        { status, headers: { 'content-type': 'application/json' } },
      );
    };
  };

  const assertOneBodylessGet = () => {
    assert.equal(calls.length, 1);
    assert.equal(calls[0][0], '/api/v1/nodes');
    assert.deepEqual(calls[0][1], { method: 'GET' });
    assert.equal(new URL(calls[0][0], 'http://same-origin').search, '');
    assert.equal(Object.hasOwn(calls[0][1], 'body'), false);
  };

  setFetch({
    ok: true,
    request_id: 'req-success',
    data: [
      row('node-alpha', 'Alpha', 'alpha.example', 22, 'cred-alpha'),
      row('node-zulu', 'Zulu', 'zulu.example', 2222, 'cred-zulu'),
    ],
  });
  let result = await restApiClient.listNodes();
  assert.deepEqual(result, {
    ok: true,
    value: [
      {
        id: 'node-alpha',
        alias: 'Alpha',
        host: 'alpha.example',
        sshPort: 22,
        credentialId: 'cred-alpha',
        createdAt: timestamp,
        updatedAt: timestamp,
      },
      {
        id: 'node-zulu',
        alias: 'Zulu',
        host: 'zulu.example',
        sshPort: 2222,
        credentialId: 'cred-zulu',
        createdAt: timestamp,
        updatedAt: timestamp,
      },
    ],
  });
  assert.deepEqual(Object.keys(result.value[0]), [
    'id',
    'alias',
    'host',
    'sshPort',
    'credentialId',
    'createdAt',
    'updatedAt',
  ]);
  assertOneBodylessGet();

  setFetch({ ok: true, request_id: 'req-empty', data: [] });
  result = await restApiClient.listNodes();
  assert.deepEqual(result, { ok: true, value: [] });
  assertOneBodylessGet();

  setFetch({
    ok: false,
    request_id: 'req-backend',
    error: {
      code: 'NODE_LIST_FAILED',
      message: 'read failed',
      details: { phase: 'query', source: 'sqlite' },
    },
  }, 503);
  result = await restApiClient.listNodes();
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'fetch',
      cause: 'backend_error',
      message: 'read failed',
      code: 'NODE_LIST_FAILED',
      requestId: 'req-backend',
      details: { phase: 'query', source: 'sqlite' },
    },
  });
  assertOneBodylessGet();

  for (const body of [
    'not-json',
    { ok: true, request_id: 'req-bad-envelope', data: {} },
    { ok: true, request_id: 'req-bad-row', data: [{ id: 'node-bad' }] },
  ]) {
    setFetch(body);
    result = await restApiClient.listNodes();
    assert.deepEqual(result, {
      ok: false,
      error: { phase: 'fetch', cause: 'invalid_response', message: 'Node list response is invalid' },
    });
    assertOneBodylessGet();
  }

  setFetch(null, 200, true);
  result = await restApiClient.listNodes();
  assert.deepEqual(result, {
    ok: false,
    error: { phase: 'network', cause: 'unreachable', message: 'Node list request is unreachable' },
  });
  assertOneBodylessGet();

  console.log('restApiClient contract test: PASS');
} finally {
  await vite.close();
}
