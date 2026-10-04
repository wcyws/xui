import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import { createServer } from 'vite';
import { stringify } from 'lossless-json';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
try {
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const nodeId = 'node/compare ?';
  const timestamp = '2026-10-04T01:02:03.123456789Z';
  const current = { node_id: nodeId, draft_version: 9, updated_at: timestamp };
  const applied = { node_id: nodeId, revision_id: 'original-immutable', draft_version: 7, created_at: timestamp };
  const compared = { node_id: nodeId, status: 'compared', current, applied, changed: false, business_changes: [], json_changes: [] };
  const noApplied = { ...compared, status: 'no_applied_revision', applied: null, changed: null };
  const calls = [];
  const respond = (data, status = 200, raw = false) => {
    calls.length = 0;
    globalThis.fetch = async (...args) => { calls.push(args); return new Response(raw ? data : stringify({ ok: true, request_id: 'req-compare', data }), { status }); };
  };
  const checkGet = () => assert.deepEqual(calls, [[`/api/v1/nodes/${encodeURIComponent(nodeId)}/draft/diff`, { method: 'GET' }]]);
  for (const value of [compared, noApplied]) {
    respond(value);
    const result = await restApiClient.diffDraft(nodeId);
    assert.equal(result.ok, true);
    assert.equal(stringify(result.value), stringify(value));
    checkGet();
  }
  respond(`{"ok":true,"request_id":"req-precise","data":{
    "node_id":"${nodeId}","status":"compared","current":{"node_id":"${nodeId}","draft_version":9007199254740993,"updated_at":"${timestamp}"},
    "applied":${stringify(applied)},"changed":true,
    "business_changes":[{"section":"raw_patch","operation":"replace","path":"/value/n","before":9007199254740993123,"after":9007199254740993124}],
    "json_changes":[{"operation":"add","path":"/nil","after":null},{"operation":"remove","path":"/flag","before":false},
      {"operation":"replace","path":"/decimal","before":2.370,"after":2.37}]}}`, 200, true);
  const precise = await restApiClient.diffDraft(nodeId);
  assert.equal(precise.ok, true);
  assert.equal(String(precise.value.current.draft_version), '9007199254740993');
  assert.equal(stringify(precise.value.business_changes[0].before), '9007199254740993123');
  assert.equal(Object.hasOwn(precise.value.json_changes[0], 'before'), false);
  assert.equal(precise.value.json_changes[0].after, null);
  assert.equal(precise.value.json_changes[1].before, false);
  assert.equal(Object.hasOwn(precise.value.json_changes[1], 'after'), false);
  assert.equal(stringify(precise.value.json_changes[2].before), '2.370');
  checkGet();

  for (const malformed of [
    { ...compared, status: 'unknown' }, { ...compared, applied: null },
    { ...compared, current: { ...current, node_id: 'other' } },
    { ...compared, applied: { ...applied, node_id: 'other' } },
    { ...compared, applied: { ...applied, revision_id: '' } },
    { ...compared, current: { ...current, draft_version: 2.5 } },
    { ...compared, current: { ...current, updated_at: 'invalid' } },
    { ...compared, changed: true }, { ...compared, json_changes: null },
    { ...noApplied, changed: false }, { ...noApplied, applied },
    { ...noApplied, json_changes: [{ operation: 'add', path: '', after: null }] },
    { ...compared, changed: true, json_changes: [{ operation: 'add', path: '/x', before: null, after: null }] },
    { ...compared, changed: true, json_changes: [{ operation: 'remove', path: '/x' }] },
    { ...compared, changed: true, json_changes: [{ operation: 'replace', path: '/x', before: 0 }] },
    { ...compared, changed: true, business_changes: [{ section: 'clients', operation: 'replace', path: '/Name', before: '', after: 'new' }] },
  ]) {
    respond(malformed);
    const result = await restApiClient.diffDraft(nodeId);
    assert.equal(result.ok, false);
    assert.equal(result.error.cause, 'invalid_response');
    checkGet();
  }
  for (const [status, code] of [[404, 'NOT_FOUND'], [409, 'CONFLICT'], [500, 'INTERNAL_ERROR']]) {
    const error = { ok: false, request_id: 'req-error', error: { code, message: 'safe failure', details: { node_id: nodeId, phase: 'read' } } };
    respond(stringify(error), status, true);
    const result = await restApiClient.diffDraft(nodeId);
    assert.equal(result.ok, false);
    assert.equal(result.error.code, code);
    assert.equal(result.error.requestId, 'req-error');
    assert.deepEqual(result.error.details, error.error.details);
    checkGet();
  }
  globalThis.fetch = async () => { throw new TypeError('offline'); };
  assert.equal((await restApiClient.diffDraft(nodeId)).error.cause, 'unreachable');
  assert.equal((await mockApiClient.diffDraft(nodeId)).ok, false);
  assert.equal((await unavailableApiClient.diffDraft(nodeId)).ok, false);
  console.log('Draft Diff REST contract passed: one encoded bodyless GET, exact numbers and presence, provenance/states, malformed responses, real errors, honest unavailable clients.');
} finally { globalThis.fetch = originalFetch; await vite.close(); }
