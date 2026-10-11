import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';

export async function testNodeUpdateREST(assert: any) {
  const original = globalThis.fetch;
  const id = ' node/one?#节点 ';
  const time = '2026-10-11T00:00:00Z';
  const persisted = { ID: id, Alias: 'name', Host: 'host', SSHPort: 2222, CredentialID: 'credential/one', CreatedAt: time, UpdatedAt: time };
  const calls: any[] = [];
  const respond = (body: unknown, status = 200) => { globalThis.fetch = async (...args) => { calls.push(args); return new Response(JSON.stringify(body), { status }); }; };
  try {
    for (const patch of [{ alias: 'next' }, { host: 'next' }, { ssh_port: 65535 }, { credential_id: 'other' }, { alias: 'next', host: 'next', ssh_port: 23, credential_id: 'other' }]) {
      respond({ ok: true, request_id: 'saved', data: persisted });
      assert.deepEqual(await restApiClient.updateNode(id, patch), { ok: true, value: persisted });
      assert.equal(calls.at(-1)[0], '/api/v1/nodes/%20node%2Fone%3F%23%E8%8A%82%E7%82%B9%20');
      assert.equal(calls.at(-1)[1].method, 'PATCH');
      assert.deepEqual(JSON.parse(calls.at(-1)[1].body), patch);
    }
    for (const data of [{ ...persisted, ID: 'wrong' }, { ...persisted, SSHPort: '2222' }, { ...persisted, CreatedAt: undefined }]) {
      respond({ ok: true, request_id: 'bad', data }); assert.equal((await restApiClient.updateNode(id, { alias: 'next' })).ok, false);
    }
    respond({ ok: false, request_id: 'save-failure', error: { code: 'INVALID_INPUT', message: 'invalid' } }, 400);
    const failed = await restApiClient.updateNode(id, { alias: '' });
    assert.equal(failed.ok, false);
    if (!failed.ok) { assert.equal(failed.error.code, 'INVALID_INPUT'); assert.equal(failed.error.requestId, 'save-failure'); }
    globalThis.fetch = async () => { throw new Error('transport'); };
    assert.equal((await restApiClient.updateNode(id, { alias: 'next' })).ok, false);
    assert.equal((await mockApiClient.updateNode(id, { alias: 'next' })).ok, false);
    assert.equal((await unavailableApiClient.updateNode(id, { alias: 'next' })).ok, false);
  } finally { globalThis.fetch = original; }
}
