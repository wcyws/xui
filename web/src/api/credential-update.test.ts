import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';
export async function testCredentialUpdateREST(assert: any) {
  const original = globalThis.fetch;
  const id = 'credential/one?#秘密';
  const safe = { id, name: 'saved', type: 'private_key', updated_at: '2026-10-11T00:00:00Z' };
  let calls: any[] = [];
  const respond = (data: unknown, status = 200) => { globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify(data), { status }); }; };
  try {
    for (const patch of [{ name: 'next' }, { username: ' 用户 ' }, { secret: ' UTF-8 密码\n' }, { type: 'private_key' as const, secret: 'PEM\n私钥\n' }]) {
      respond({ ok: true, request_id: 'saved', data: safe });
      assert.deepEqual(await restApiClient.updateCredential(id, patch), { ok: true, value: safe });
      assert.equal(calls.at(-1)[0], '/api/v1/credentials/' + encodeURIComponent(id));
      assert.equal(calls.at(-1)[1].method, 'PATCH');
      assert.deepEqual(JSON.parse(calls.at(-1)[1].body), patch);
    }
    for (const data of [{ ...safe, id: 'another' }, { ...safe, username: 'leak' }, { ...safe, secret: 'leak' }, { ...safe, updated_at: 'bad' }]) {
      respond({ ok: true, request_id: 'bad', data }); assert.equal((await restApiClient.updateCredential(id, { name: 'next' })).ok, false);
    }
    respond({ ok: false, request_id: 'failed', error: { code: 'INVALID_ARGUMENT', message: 'invalid' } }, 400);
    const failed = await restApiClient.updateCredential(id, { username: ' ' });
    assert.equal(failed.ok, false);
    if (!failed.ok) { assert.equal(failed.error.code, 'INVALID_ARGUMENT'); assert.equal(failed.error.requestId, 'failed'); assert.equal(failed.error.cause, 'backend_error'); }
    globalThis.fetch = async () => { throw new Error('transport'); };
    const unknown = await restApiClient.updateCredential(id, { secret: 'new' });
    assert.equal(unknown.ok, false); if (!unknown.ok) assert.equal(unknown.error.cause, 'unreachable');
    assert.equal((await mockApiClient.updateCredential(id, { name: 'new' })).ok, false);
    assert.equal((await unavailableApiClient.updateCredential(id, { name: 'new' })).ok, false);
  } finally { globalThis.fetch = original; }
}
