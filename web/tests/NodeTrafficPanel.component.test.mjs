import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodeTrafficPanel } = await vite.ssrLoadModule('/src/features/traffic/NodeTrafficPanel.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const time = '2026-10-04T00:00:00.123456789Z', old = '2020-01-02T03:04:05.987654321Z';
  const direction = { scope_id: 'client', uplink_total: 'BIG', downlink_total: 0, cycle_usage: 1536, updated_at: old };
  let value = { node_id: 'first', source: 'persisted_node_counters', read_at: time, node: { inbound_total: 'BIG', outbound_total: 'MAX', cycle_usage: 1536, updated_at: old }, clients: [direction], inbounds: [], outbounds: [] };
  let failure = false, defer = false, finish;
  const calls = [];
  globalThis.fetch = async (path, options) => {
    calls.push(path); assert.deepEqual(options, { method: 'GET' });
    if (failure) return new Response(JSON.stringify({ ok: false, request_id: 'read-failed', error: { code: 'UNAVAILABLE', message: 'Node unavailable' } }), { status: 503 });
    const saved = structuredClone(value);
    const response = () => new Response(JSON.stringify({ ok: true, request_id: 'read', data: saved }).replaceAll('"BIG"', '9007199254740993').replaceAll('"MAX"', '9223372036854775807'));
    if (defer) { defer = false; return new Promise((resolve) => { finish = () => resolve(response()); }); }
    return response();
  };
  const tree = (id) => React.createElement(ApiProvider, { client: restApiClient }, React.createElement(NodeTrafficPanel, { nodeId: id }));
  const text = (v) => typeof v === 'string' ? v : Array.isArray(v) ? v.map(text).join('') : v?.children ? text(v.children) : '';
  const markup = () => text(renderer.toJSON());
  const refresh = async () => { await act(async () => { await renderer.root.findByType('button').props.onClick(); }); };
  await act(async () => { renderer = create(tree('first')); });
  assert.deepEqual(calls, ['/api/v1/nodes/first/traffic']);
  for (const pattern of [/9007199254740993 bytes · 8 PiB/, /9223372036854775807 bytes · 8 EiB/, /1536 bytes · 1.5 KiB/, /2020-01-02T03:04:05.987654321Z/, /采集完整性和新鲜度未证明/]) assert.match(markup(), pattern);
  failure = true; await refresh();
  assert.match(markup(), /unavailable/); assert.match(markup(), /旧观察/); assert.match(markup(), /2026-10-04T00:00:00.123456789Z/);
  failure = false; value.node = null; await refresh();
  assert.match(markup(), /准确 Node 计数缺失/); assert.match(markup(), /9007199254740993 bytes/);
  value = { ...value, node_id: 'second', clients: [] }; defer = true;
  await act(async () => { void renderer.root.findByType('button').props.onClick(); });
  await act(async () => { renderer.update(tree('second')); finish(); });
  assert.match(markup(), /second/); assert.doesNotMatch(markup(), /9007199254740993 bytes/);
  assert.equal(calls.length, 5, 'only mount/explicit GET; no reset, poll or retry');
  console.log('NodeTrafficPanel PASS: exact bytes, original times, null with preserved directions, stale observation and late target; REST fixtures only');
} finally {
  globalThis.fetch = originalFetch;
  if (renderer) await act(async () => renderer.unmount());
  await vite.close();
}
