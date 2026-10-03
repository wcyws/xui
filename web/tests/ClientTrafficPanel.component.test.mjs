import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { ClientTrafficPanel } = await vite.ssrLoadModule('/src/features/traffic/ClientTrafficPanel.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const time = '2026-10-04T00:00:00.123456789Z';
  const sourceTime = '2020-01-02T00:00:00.987654321Z';
  const ledger = (id) => ({ client_id: id, usage: { lifetime_uplink: 'BIG', lifetime_downlink: 'MAX',
    cycle_uplink: 1536, cycle_downlink: 0, received_at: time }, watermarks: [
    { node_id: 'historical-unbound', uplink_high_watermark: 'BIG', downlink_high_watermark: 2048, source: 'persisted_node_counters', source_updated_at: sourceTime, received_at: time },
    { node_id: 'zero-node', uplink_high_watermark: 0, downlink_high_watermark: 0, source: 'persisted_node_counters', source_updated_at: sourceTime, received_at: time },
  ] });
  const response = (data) => new Response(JSON.stringify({ ok: true, request_id: 'ledger-request', data })
    .replaceAll('"BIG"', '9007199254740993').replaceAll('"MAX"', '9223372036854775807'));
  let current = ledger('first'), failure = false, deferred = false, finish;
  const calls = [];
  globalThis.fetch = async (path, options) => {
    assert.deepEqual(options, { method: 'GET' });
    calls.push(path);
    if (failure) return new Response(JSON.stringify({ ok: false, request_id: 'ledger-failure', error: { code: 'UNAVAILABLE', message: 'Ledger unavailable', details: { phase: 'read' } } }), { status: 503 });
    const saved = structuredClone(current);
    if (deferred) { deferred = false; return new Promise((resolve) => { finish = () => resolve(response(saved)); }); }
    return response(saved);
  };
  const tree = (id, api = restApiClient) => React.createElement(ApiProvider, { client: api }, React.createElement(ClientTrafficPanel, { clientId: id }));
  function text(node) { return typeof node === 'string' ? node : Array.isArray(node) ? node.map(text).join('') : node?.children ? text(node.children) : ''; }
  const markup = () => text(renderer.toJSON());
  const refresh = async () => { await act(async () => { await renderer.root.findByType('button').props.onClick(); }); };
  await act(async () => { renderer = create(tree('first')); });
  assert.deepEqual(calls, ['/api/v1/clients/first/traffic']);
  assert.match(markup(), /9007199254740993 bytes · 8 PiB/);
  assert.match(markup(), /9223372036854775807 bytes · 8 EiB/);
  assert.match(markup(), /1536 bytes · 1.5 KiB/);
  assert.match(markup(), /0 bytes · 0 B/);
  assert.match(markup(), /historical-unbound/);
  assert.match(markup(), /zero-node/);
  assert.match(markup(), /2020-01-02T00:00:00.987654321Z/);
  assert.match(markup(), /2026-10-04T00:00:00.123456789Z/);
  assert.match(markup(), /本次账本读取无法确认节点当前同步与执行状态/);
  assert.equal(renderer.root.findAllByType('tr').length, 3);
  deferred = true;
  await act(async () => { void renderer.root.findByType('button').props.onClick(); });
  assert.match(markup(), /正在读取账本/);
  assert.doesNotMatch(markup(), /9007199254740993 bytes/);
  assert.equal(renderer.root.findByType('button').props.disabled, true);
  await act(async () => { finish(); });
  failure = true;
  await refresh();
  assert.match(markup(), /账本读取失败|ledger-failure|UNAVAILABLE/);
  assert.doesNotMatch(markup(), /9007199254740993 bytes|尚无全局 B 用量记录/);
  failure = false;
  current = { client_id: 'first', usage: null, watermarks: ledger('first').watermarks };
  await refresh();
  assert.match(markup(), /尚无全局 B 用量记录/);
  assert.equal(renderer.root.findAllByType('tr').length, 3, 'no usage must still show every watermark');
  current = { client_id: 'first', usage: { lifetime_uplink: 0, lifetime_downlink: 0, cycle_uplink: 0, cycle_downlink: 0, received_at: time }, watermarks: [] };
  await refresh();
  assert.match(markup(), /0 bytes · 0 B/);
  assert.match(markup(), /尚无节点贡献记录/);
  assert.doesNotMatch(markup(), /尚无全局 B 用量记录/);
  current = { client_id: 'first', usage: null, watermarks: [] };
  await refresh();
  assert.match(markup(), /尚无全局 B 用量记录/);
  assert.match(markup(), /尚无节点贡献记录/);
  // An older target's success cannot overwrite a newer target's ledger.
  current = ledger('first'); deferred = true;
  await act(async () => { void renderer.root.findByType('button').props.onClick(); });
  current = { client_id: 'second', usage: null, watermarks: [] };
  await act(async () => { renderer.update(tree('second')); });
  await act(async () => { finish(); });
  assert.match(markup(), /second/);
  assert.doesNotMatch(markup(), /historical-unbound|9007199254740993 bytes/);
  // API replacement and unmount invalidate in-flight responses too.
  current = ledger('second'); deferred = true;
  await act(async () => { void renderer.root.findByType('button').props.onClick(); });
  await act(async () => { renderer.update(tree('second', unavailableApiClient)); });
  await act(async () => { finish(); });
  assert.match(markup(), /账本读取失败/);
  assert.doesNotMatch(markup(), /9007199254740993 bytes/);
  deferred = true;
  await act(async () => { renderer.update(tree('second')); });
  await act(async () => { renderer.unmount(); finish(); });
  console.log('ClientTrafficPanel public interaction test: PASS (REST fixtures only; real ledger/HTTP proved in Go integration)');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
