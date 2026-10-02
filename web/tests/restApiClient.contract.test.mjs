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

  const assertOneBodylessKernelGet = (path) => {
    assert.equal(calls.length, 1);
    assert.equal(calls[0][0], path);
    assert.deepEqual(calls[0][1], { method: 'GET' });
    assert.equal(new URL(calls[0][0], 'http://same-origin').search, '');
    assert.equal(Object.hasOwn(calls[0][1], 'body'), false);
  };

  const assertOneBodylessTaskGet = () => {
    assert.equal(calls.length, 1);
    assert.equal(calls[0][0], '/api/v1/tasks?limit=20');
    assert.deepEqual(calls[0][1], { method: 'GET' });
    assert.equal(new URL(calls[0][0], 'http://same-origin').search, '?limit=20');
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

  setFetch({
    ok: true,
    request_id: 'req-kernels',
    data: [
      {
        name: 'linux-image-6.1.0-31-amd64',
        version: '6.1.0-31',
        architecture: 'amd64',
        package: 'ignored',
      },
      {
        name: 'linux-image-6.1.0-30-arm64',
        version: '6.1.0-30',
        architecture: 'arm64',
      },
    ],
  });
  result = await restApiClient.listAvailableKernels('node/alpha one');
  assert.deepEqual(result, {
    ok: true,
    value: [
      {
        name: 'linux-image-6.1.0-31-amd64',
        version: '6.1.0-31',
        architecture: 'amd64',
      },
      {
        name: 'linux-image-6.1.0-30-arm64',
        version: '6.1.0-30',
        architecture: 'arm64',
      },
    ],
  });
  assert.deepEqual(Object.keys(result.value[0]), ['name', 'version', 'architecture']);
  assertOneBodylessKernelGet('/api/v1/nodes/node%2Falpha%20one/system/kernels');

  setFetch({ ok: true, request_id: 'req-kernels-empty', data: [] });
  result = await restApiClient.listAvailableKernels('node-empty');
  assert.deepEqual(result, { ok: true, value: [] });
  assertOneBodylessKernelGet('/api/v1/nodes/node-empty/system/kernels');

  setFetch({
    ok: false,
    request_id: 'req-kernels-backend',
    error: {
      code: 'KERNEL_LIST_FAILED',
      message: 'kernel read failed',
      details: { phase: 'query', source: 'apt' },
    },
  }, 503);
  result = await restApiClient.listAvailableKernels('node-backend');
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'fetch',
      cause: 'backend_error',
      message: 'kernel read failed',
      code: 'KERNEL_LIST_FAILED',
      requestId: 'req-kernels-backend',
      details: { phase: 'query', source: 'apt' },
    },
  });
  assertOneBodylessKernelGet('/api/v1/nodes/node-backend/system/kernels');

  for (const body of [
    'not-json',
    { ok: true, request_id: 'req-kernels-bad-envelope', data: {} },
    { ok: true, request_id: 'req-kernels-bad-row', data: [{ name: 'linux-image-bad' }] },
  ]) {
    setFetch(body);
    result = await restApiClient.listAvailableKernels('node-invalid');
    assert.deepEqual(result, {
      ok: false,
      error: {
        phase: 'fetch',
        cause: 'invalid_response',
        message: 'Kernel list response is invalid',
      },
    });
    assertOneBodylessKernelGet('/api/v1/nodes/node-invalid/system/kernels');
  }

  setFetch(null, 200, true);
  result = await restApiClient.listAvailableKernels('node-network');
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'network',
      cause: 'unreachable',
      message: 'Kernel list request is unreachable',
    },
  });
  assertOneBodylessKernelGet('/api/v1/nodes/node-network/system/kernels');

  const task = {
    id: 'task-opaque-1',
    kind: 'node_provision',
    node_id: null,
    status: 'running',
    phase: 'apply',
    progress: 37,
    payload: { target: 'must-stay-opaque', nested: { value: true } },
    created_at: timestamp,
    updated_at: timestamp,
    ignored: 'not part of the contract',
  };
  setFetch({ ok: true, request_id: 'req-tasks', data: [task] });
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: true,
    value: [
      {
        id: 'task-opaque-1',
        kind: 'node_provision',
        node_id: null,
        status: 'running',
        phase: 'apply',
        progress: 37,
        payload: { target: 'must-stay-opaque', nested: { value: true } },
        created_at: timestamp,
        updated_at: timestamp,
      },
    ],
  });
  assert.deepEqual(Object.keys(result.value[0]), [
    'id',
    'kind',
    'node_id',
    'status',
    'phase',
    'progress',
    'payload',
    'created_at',
    'updated_at',
  ]);
  assertOneBodylessTaskGet();

  const queuedTask = {
    id: 'task-queued-1',
    kind: 'node_provision',
    node_id: 'node-alpha',
    status: 'queued',
    phase: '',
    progress: 0,
    payload: { requested_by: 'test' },
    created_at: timestamp,
    updated_at: timestamp,
  };
  setFetch({ ok: true, request_id: 'req-tasks-queued', data: [queuedTask] });
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: true,
    value: [queuedTask],
  });
  assertOneBodylessTaskGet();

  setFetch({
    ok: false,
    request_id: 'req-tasks-backend',
    error: { code: 'TASK_LIST_FAILED', message: 'task read failed' },
  }, 503);
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'fetch',
      cause: 'backend_error',
      message: 'task read failed',
      code: 'TASK_LIST_FAILED',
      requestId: 'req-tasks-backend',
    },
  });
  assertOneBodylessTaskGet();

  setFetch(null, 200, true);
  result = await restApiClient.listTaskRecords();
  assert.deepEqual(result, {
    ok: false,
    error: {
      phase: 'network',
      cause: 'unreachable',
      message: 'Task list request is unreachable',
    },
  });
  assertOneBodylessTaskGet();

  const nodeId = 'node/alpha ?';
  const accepted = { ...queuedTask, id: 'task/accepted ?', kind: 'opaque.kind', payload: null };
  setFetch({ ok: true, request_id: 'req-push', data: accepted }, 202);
  result = await restApiClient.pushNodeConfig(nodeId);
  assert.deepEqual(result, { ok: true, value: accepted });
  assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/push`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}',
  }]]);

  const finalTask = { ...accepted, status: 'succeeded', phase: 'applied', progress: 109 };
  setFetch({ ok: true, request_id: 'req-task-get', data: finalTask });
  result = await restApiClient.getTaskRecord(accepted.id);
  assert.deepEqual(result, { ok: true, value: finalTask });
  assert.deepEqual(calls, [[`/api/v1/tasks/${encodeURIComponent(accepted.id)}`, { method: 'GET' }]]);

  const unknownTask = { ...accepted, status: 'failed', phase: 'unknown', payload: { outcome: 'opaque' } };
  setFetch({ ok: true, request_id: 'req-task-unknown', data: unknownTask });
  assert.deepEqual(await restApiClient.getTaskRecord(accepted.id), { ok: true, value: unknownTask });
  assert.equal(calls.length, 1);

  const backendBody = {
    ok: false, request_id: 'req-operation-error',
    error: { code: 'UNAVAILABLE', message: 'provider unavailable', details: { phase: 'prepare' } },
  };
  for (const invoke of [
    () => restApiClient.pushNodeConfig(nodeId),
    () => restApiClient.getTaskRecord(accepted.id),
  ]) {
    setFetch(backendBody, 503);
    assert.deepEqual(await invoke(), {
      ok: false,
      error: {
        phase: 'fetch', cause: 'backend_error', message: backendBody.error.message,
        code: backendBody.error.code, requestId: backendBody.request_id, details: backendBody.error.details,
      },
    });
    assert.equal(calls.length, 1);
  }

  // An absent/invalid acceptance cannot prove that the Node failed or succeeded.
  for (const [body, status, networkFailure] of [
    [null, 202, true], ['invalid JSON', 202, false],
    [{ ok: true, request_id: 'req-wrong-status', data: accepted }, 200, false],
  ]) {
    setFetch(body, status, networkFailure);
    result = await restApiClient.pushNodeConfig(nodeId);
    assert.equal(result.ok, false);
    assert.match(result.error.message, /result is unknown/);
    assert.equal(calls.length, 1);
  }

  setFetch({ ok: true, request_id: 'req-other-id', data: { ...finalTask, id: 'other-task' } });
  result = await restApiClient.getTaskRecord(accepted.id);
  assert.equal(result.ok, false);
  assert.equal(result.error.cause, 'invalid_response');
  assert.equal(calls.length, 1);

  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  calls.length = 0;
  for (const client of [mockApiClient, unavailableApiClient]) {
    assert.equal((await client.pushNodeConfig(nodeId)).ok, false);
    assert.equal((await client.getTaskRecord(accepted.id)).ok, false);
  }
  assert.equal(calls.length, 0);

  console.log('restApiClient contract test: PASS');
} finally {
  await vite.close();
}
