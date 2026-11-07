import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';
import { isLosslessNumber } from 'lossless-json';
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
try {
  const { restApiClient: api } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const draft = (inbounds, outbounds, id = 'worker /? import') => `{"node_id":${JSON.stringify(id)},"draft_version":9007199254741033,"document":{"schema_version":"xui-draft/v1","inbounds":${inbounds},"outbounds":${outbounds},"core":{"core_type":"xray","target_version":"26.7.28","api_address":"127.0.0.1:19857"},"raw_patch":{"present":true,"value":{"n":9007199254741037,"fraction":4.200}}},"created_at":"2024-06-07T08:09:10Z","updated_at":"2026-11-07T00:00:00Z","last_applied_revision":"worker-history"}`;
  const file = new File([draft('null', '[]', 'source-file')], 'worker.json', { type: 'application/json' });
  const abort = new AbortController(); const calls = [];
  let response = draft('null', '[]');
  globalThis.fetch = async (url, init) => { calls.push({ url, init }); return new Response(`{"ok":true,"request_id":"worker-request","data":${response}}`, { status: 200 }); };
  for (const [ib, ob] of [['null', '[]'], ['[]', 'null'], ['null', 'null']]) {
    response = draft(ib, ob);
    const r = await api.importNodeDraft('worker /? import', file, abort.signal);
    assert.equal(r.ok, true); assert.equal(r.value.document.inbounds === null, ib === 'null'); assert.equal(r.value.document.outbounds === null, ob === 'null');
    assert.equal(String(r.value.draft_version), '9007199254741033'); assert.equal(isLosslessNumber(r.value.draft_version), true);
    assert.equal(String(r.value.document.raw_patch.value.n), '9007199254741037'); assert.equal(String(r.value.document.raw_patch.value.fraction), '4.200');
    const { url, init } = calls.at(-1); assert.equal(url, '/api/v1/nodes/worker%20%2F%3F%20import/draft/import'); assert.equal(init.method, 'POST'); assert.equal(init.body, file); assert.equal(init.signal, abort.signal); assert.equal(init.headers['Content-Type'], 'application/json');
    globalThis.fetch = async () => new Response(`{"ok":true,"request_id":"get-worker","data":{"draft":${response},"node_clients":[]}}`, { status: 200 });
    assert.equal((await api.getDraft('worker /? import')).ok, true);
    globalThis.fetch = async (url, init) => { calls.push({ url, init }); return new Response(`{"ok":true,"request_id":"worker-request","data":${response}}`, { status: 200 }); };
  }
  response = draft('{}', '[]'); assert.equal((await api.importNodeDraft('worker /? import', file)).ok, false);
  response = draft('[]', '[]', 'wrong-target'); assert.equal((await api.importNodeDraft('worker /? import', file)).ok, false);
  globalThis.fetch = async () => new Response('{"ok":false,"request_id":"bad-file","error":{"code":"API_BAD_JSON","message":"request body has the wrong type"}}', { status: 400 });
  const failure = await api.importNodeDraft('worker /? import', file); assert.equal(failure.ok, false); assert.equal(failure.error.code, 'API_BAD_JSON'); assert.equal(failure.error.requestId, 'bad-file');
  globalThis.fetch = async () => { throw new Error('disconnect'); }; assert.equal((await api.importNodeDraft('worker /? import', file)).ok, false);
  assert.equal((await unavailableApiClient.importNodeDraft('worker', file)).ok, false);
  // The explicit mock delegates the new method to the unavailable adapter.
  assert.equal((await mockApiClient.importNodeDraft('worker', file)).ok, false);
  console.log('Draft import REST: PASS (original File body, independent null lists, lossless saved response, errors/target)');
} finally { globalThis.fetch = originalFetch; await vite.close(); }
