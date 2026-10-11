import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';

export async function testCredentialDeleteREST(assert: any) {
  const original = globalThis.fetch;
  const id = 'credential/one?#秘密';
  const calls: any[] = [];
  function respond(body: unknown, status = 200) {
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify(body), { status }); };
  }
  try {
    respond({ ok: true, request_id: 'deleted', data: { id } });
    assert.deepEqual(await restApiClient.deleteCredential(id), { ok: true, value: { id } });
    assert.equal(calls[0][0], '/api/v1/credentials/' + encodeURIComponent(id));
    assert.deepEqual(calls[0][1], { method: 'DELETE' });
    for (const data of [null, {}, { id: 'another' }, { id, secret: 'leak' }]) {
      respond({ ok: true, request_id: 'unchecked', data });
      const value = await restApiClient.deleteCredential(id);
      assert.equal(value.ok, false);
      if (!value.ok) assert.equal(value.error.cause, 'invalid_response');
    }
    for (const [status, code, message] of [[500, 'INTERNAL_ERROR', 'internal error'], [404, 'NOT_FOUND', 'not found']] as const) {
      respond({ ok: false, request_id: 'original-request', error: { code, message } }, status);
      const value = await restApiClient.deleteCredential(id);
      assert.equal(value.ok, false);
      if (!value.ok) { assert.equal(value.error.cause, 'backend_error'); assert.equal(value.error.code, code); assert.equal(value.error.requestId, 'original-request'); }
    }
    globalThis.fetch = async () => { calls.push('lost'); throw new Error('lost'); };
    const before = calls.length;
    const value = await restApiClient.deleteCredential(id);
    assert.equal(value.ok, false); assert.equal(calls.length, before + 1);
    if (!value.ok) assert.equal(value.error.cause, 'unreachable');
    globalThis.fetch = async () => new Response('invalid json');
    assert.equal((await restApiClient.deleteCredential(id)).ok, false);
    assert.equal((await mockApiClient.deleteCredential(id)).ok, false);
    assert.equal((await unavailableApiClient.deleteCredential(id)).ok, false);
  } finally { globalThis.fetch = original; }
}
