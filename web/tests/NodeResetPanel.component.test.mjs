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
  const { NodeResetPanel } = await vite.ssrLoadModule('/src/features/traffic/NodeResetPanel.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const time = '2026-10-04T00:00:00.123456789Z';
  const task = (node, id = 'task / 1') => ({ id, kind: 'node.traffic.reset', node_id: node, status: 'queued', phase: 'queued', progress: 0, created_at: time, updated_at: time, payload: { node_id: node, outcome: 'queued', received: null } });
  let value = task('node / 1'), failure = false, defer = false, finish;
  const calls = [];
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]); if (failure) throw new TypeError('lost transport');
    const saved = structuredClone(value), response = () => new Response(JSON.stringify({ ok: true, request_id: 'reset', data: saved }), { status: options.method === 'POST' ? 202 : 200 });
    if (defer) { defer = false; return new Promise((resolve) => { finish = () => resolve(response()); }); }
    return response();
  };
  const tree = (id, blocked = false) => React.createElement(ApiProvider, { client: restApiClient }, React.createElement(NodeResetPanel, { nodeId: id, blocked }));
  const text = (v) => typeof v === 'string' ? v : Array.isArray(v) ? v.map(text).join('') : v?.children ? text(v.children) : '';
  const markup = () => text(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((b) => text(b.props.children) === label);
  const click = async (label) => { await act(async () => { await button(label).props.onClick(); }); };
  await act(async () => { renderer = create(tree('node / 1')); });
  assert.equal(calls.length, 0);
  await click('重置此 Node A 本周期');
  assert.deepEqual(calls, [['/api/v1/nodes/node%20%2F%201/traffic/reset', { method: 'POST' }]]);
  assert.match(markup(), /queued/); assert.doesNotMatch(markup(), /已提交重置/);
  value.status = 'failed'; value.phase = 'enforcement_failed';
  value.payload = { node_id: 'node / 1', outcome: 'enforcement_failed', transport_error: 'traffic.reset_transport_failed', received: { node_id: 'node / 1', reset_committed: true, reset_epoch: time, node_cycle_usage: 0, execution: 'unavailable', enforcement: null, recovery: null, failure_phase: 'unavailable' } };
  await click('读取重置 Task');
  assert.deepEqual(calls[1], ['/api/v1/tasks/task%20%2F%201', { method: 'GET' }]);
  assert.match(markup(), /已提交重置/); assert.match(markup(), /unavailable/); assert.match(markup(), /traffic.reset_transport_failed/);
  value.payload = { node_id: 'node / 1', outcome: 'unknown', received: null, transport_error: 'traffic.reset_transport_failed' };
  value.phase = 'unknown';
  await click('读取重置 Task');
  assert.match(markup(), /本次结果：unknown/); assert.match(markup(), /提交未知/); assert.doesNotMatch(markup(), /已提交重置/);
  failure = true; await click('读取重置 Task'); await click('重置此 Node A 本周期');
  assert.match(markup(), /task \/ 1/); assert.match(markup(), /本次接受与提交结果未知/);
  failure = false; value = task('node / 1', 'late-task'); defer = true;
  await act(async () => { void button('重置此 Node A 本周期').props.onClick(); });
  await act(async () => { renderer.update(tree('second')); finish(); });
  assert.match(markup(), /second/); assert.match(markup(), /原目标：node \/ 1/); assert.doesNotMatch(markup(), /late-task/);
  value = task('other', 'task / 1'); await click('读取重置 Task');
  assert.match(markup(), /Task 关联失配/); assert.match(markup(), /原目标：node \/ 1/);
  assert.equal(calls.filter(([, o]) => o.method === 'POST').length, 3, 'only explicit reset; no mutation from Task/target changes');
  value = task('node / 1'); value.phase = 'independent-task-read'; defer = true;
  await act(async () => { void button('读取重置 Task').props.onClick(); });
  await act(async () => renderer.update(tree('second', true)));
  await act(async () => finish());
  assert.match(markup(), /independent-task-read/, 'blocking a Node action must not invalidate an independent original Task GET');
  assert.equal(button('重置此 Node A 本周期').props.disabled, true);
  assert.equal(button('读取重置 Task').props.disabled, false);
  console.log('NodeResetPanel PASS: explicit acceptance/read, commit with execution failure, exact original Task association and late target; REST fixtures only');
} finally {
  globalThis.fetch = originalFetch;
  if (renderer) await act(async () => renderer.unmount());
  await vite.close();
}
