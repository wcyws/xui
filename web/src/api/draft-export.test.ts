import { restApiClient } from './restApiClient';
import { mockApiClient } from './mockApiClient';
import { unavailableApiClient } from './unavailableApiClient';

export async function testDraftExport(assert: { equal(actual: unknown, expected: unknown): void; deepEqual(actual: unknown, expected: unknown): void }) {
  const originalFetch = globalThis.fetch;
  const signal = new AbortController().signal;
  const blob = new Blob(['{"draft_version":9007199254740993,"document":{"big":18446744073709551615}}'], { type: 'application/json' });
  const headers = { 'Content-Type': 'application/json; charset=utf-8', 'Content-Disposition': 'attachment; filename=xui-node-draft.json' };
  let calls = 0;
  try {
    globalThis.fetch = async (url, options) => {
      calls += 1;
      assert.equal(url, '/api/v1/nodes/node%20%2F%3F%E4%B8%AD%E6%96%87/draft/export');
      assert.deepEqual(options, { method: 'GET', cache: 'no-store', signal });
      return { status: 200, headers: new Headers(headers), blob: async () => blob,
        json: async () => { throw new Error('Success must not decode JSON'); },
        text: async () => { throw new Error('Success must not read text'); } } as unknown as Response;
    };
    const result = await restApiClient.exportNodeDraft('node /?中文', signal);
    assert.equal(result.ok, true);
    if (result.ok) { assert.equal(result.value.blob, blob); assert.equal(result.value.filename, 'xui-node-draft.json'); }
    assert.equal(calls, 1);
    for (const format of ['json', 'yaml'] as const) {
      const filename = `xui-node-draft.${format}`;
      const mime = format === 'yaml' ? 'application/yaml' : 'application/json; charset=utf-8';
      const original = new Blob(['original complete attachment']);
      globalThis.fetch = async (url, options) => {
        assert.equal(url, '/api/v1/nodes/node/draft/export' + (format === 'yaml' ? '?format=yaml' : ''));
        assert.deepEqual(options, { method: 'GET', cache: 'no-store', signal });
        return { status: 200, headers: new Headers({ 'Content-Type': mime, 'Content-Disposition': `attachment; filename=${filename}` }), blob: async () => original,
          json: async () => { throw Error('no success decode'); }, text: async () => { throw Error('no success text'); } } as unknown as Response;
      };
      const exported = await restApiClient.exportNodeDraft('node', signal, format);
      assert.equal(exported.ok, true);
      if (exported.ok) { assert.equal(exported.value.blob, original); assert.equal(exported.value.filename, filename); }
      for (const wrong of [{ 'Content-Type': 'text/plain', 'Content-Disposition': `attachment; filename=${filename}` }, { 'Content-Type': mime, 'Content-Disposition': 'attachment; filename=other.yaml' }, headers]) {
        if (format === 'json' && wrong === headers) continue;
        globalThis.fetch = async () => new Response('body', { headers: wrong });
        assert.equal((await restApiClient.exportNodeDraft('node', signal, format)).ok, false);
      }
      globalThis.fetch = async () => new Response('', { headers: { 'Content-Type': mime, 'Content-Disposition': `attachment; filename=${filename}` } });
      assert.equal((await restApiClient.exportNodeDraft('node', signal, format)).ok, false);
      for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.exportNodeDraft('node', signal, format)).ok, false);
    }
    for (const status of [400, 404, 500, 503]) {
      globalThis.fetch = async () => new Response('{"ok":false,"request_id":"original-error","error":{"code":"INTERNAL_ERROR","message":"safe error"}}', { status });
      const failed = await restApiClient.exportNodeDraft('node', signal, 'yaml');
      assert.equal(failed.ok, false);
      if (!failed.ok) { assert.equal(failed.error.code, 'INTERNAL_ERROR'); assert.equal(failed.error.requestId, 'original-error'); }
    }
    for (const response of [new Response('{}', { headers: { ...headers, 'Content-Type': 'text/plain' } }),
      new Response('{}', { headers: { ...headers, 'Content-Disposition': 'inline' } }),
      new Response('', { headers }), new Response('{}', { status: 404 })]) {
      globalThis.fetch = async () => response;
      assert.equal((await restApiClient.exportNodeDraft('node')).ok, false);
    }
    globalThis.fetch = async () => { throw new Error('offline'); };
    const offline = await restApiClient.exportNodeDraft('node');
    if (offline.ok) throw new Error('Expected network failure');
    assert.equal(offline.error.cause, 'unreachable');
    const abort = new AbortController(); abort.abort();
    const aborted = await restApiClient.exportNodeDraft('node', abort.signal, 'yaml');
    if (aborted.ok) throw new Error('Expected abort');
    assert.equal(aborted.error.cause, 'aborted');
    globalThis.fetch = async () => ({ status: 200, headers: new Headers(headers), blob: async () => { throw new Error('interrupted'); } } as unknown as Response);
    assert.equal((await restApiClient.exportNodeDraft('node')).ok, false);
    for (const client of [mockApiClient, unavailableApiClient]) assert.equal((await client.exportNodeDraft('node')).ok, false);
  } finally { globalThis.fetch = originalFetch; }
}
