import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
try {
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const calls = [];
  const id = 'client/with space';
  let body, status = 200, network = false;
  globalThis.fetch = async (...args) => {
    calls.push(args);
    if (network) throw new TypeError('response lost');
    return new Response(typeof body === 'string' ? body : JSON.stringify(body), { status });
  };
  for (const nodes of [['node-a', 'node-z'], []]) {
    const report = { client_id: id, affected_node_ids: nodes };
    body = { ok: true, request_id: 'delete-response', data: report };
    calls.length = 0;
    assert.deepEqual(await restApiClient.deleteClient(id), { ok: true, value: report });
    assert.deepEqual(calls, [[`/api/v1/clients/${encodeURIComponent(id)}`, { method: 'DELETE' }]]);
  }
  for (const data of [{ client_id: 'other', affected_node_ids: [] }, { client_id: id, affected_node_ids: null },
    { client_id: id, affected_node_ids: [1] }, { client_id: id, affected_node_ids: [], client: {} }]) {
    body = { ok: true, request_id: 'invalid-report', data };
    assert.equal((await restApiClient.deleteClient(id)).error.cause, 'invalid_response');
  }
  status = 404; body = { ok: false, request_id: 'delete-missing', error: { code: 'NOT_FOUND', message: 'Client was not found' } };
  const missing = await restApiClient.deleteClient(id);
  assert.equal(missing.error.code, 'NOT_FOUND');
  assert.equal(missing.error.requestId, 'delete-missing');
  status = 200; body = 'untrusted';
  assert.equal((await restApiClient.deleteClient(id)).error.cause, 'invalid_response');
  network = true; calls.length = 0;
  assert.equal((await restApiClient.deleteClient(id)).error.phase, 'network');
  assert.equal(calls.length, 1, 'lost deletion response must not retry');
  calls.length = 0;
  for (const api of [mockApiClient, unavailableApiClient]) {
    const result = await api.deleteClient(id);
    assert.equal(result.ok, false);
    assert.equal(result.error.cause, 'unreachable');
  }
  assert.equal(calls.length, 0, 'unavailable implementations must not fake/delete');
  console.log('Client DELETE REST contract: PASS');
} finally {
  globalThis.fetch = originalFetch;
  await vite.close();
}
