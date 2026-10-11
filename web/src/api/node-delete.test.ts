import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';

export async function testNodeDeleteREST(assert: any) {
  const original = globalThis.fetch;
  const id = 'node/one%2F?#秘密';
  const calls: any[] = [];
  function respond(body: unknown, status = 200) {
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify(body), { status }); };
  }
  try {
    respond({ ok: true, request_id: 'deleted', data: { id } });
    assert.deepEqual(await restApiClient.deleteNode(id), { ok: true, value: { id } });
    assert.equal(calls[0][0], '/api/v1/nodes/' + encodeURIComponent(id));
    assert.deepEqual(calls[0][1], { method: 'DELETE' });
    for (const data of [null, {}, { id: 'another' }, { id, deleted: true }]) {
      respond({ ok: true, request_id: 'unchecked', data });
      const value = await restApiClient.deleteNode(id);
      assert.equal(value.ok, false);
      if (!value.ok) assert.equal(value.error.cause, 'invalid_response');
    }
    for (const [status, code] of [[409, 'CONFLICT'], [404, 'NOT_FOUND'], [500, 'INTERNAL_ERROR']] as const) {
      respond({ ok: false, request_id: 'original-request', error: { code, message: 'safe failure' } }, status);
      const value = await restApiClient.deleteNode(id);
      assert.equal(value.ok, false);
      if (!value.ok) { assert.equal(value.error.cause, 'backend_error'); assert.equal(value.error.code, code); assert.equal(value.error.requestId, 'original-request'); }
    }
    globalThis.fetch = async () => { calls.push('lost'); throw new Error('lost'); };
    const before = calls.length;
    const lost = await restApiClient.deleteNode(id);
    assert.equal(lost.ok, false); assert.equal(calls.length, before + 1);
    if (!lost.ok) assert.equal(lost.error.cause, 'unreachable');
    assert.equal((await mockApiClient.deleteNode(id)).ok, false);
    assert.equal((await unavailableApiClient.deleteNode(id)).ok, false);
  } finally { globalThis.fetch = original; }
}
