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
  const { ClientResetPanel } = await vite.ssrLoadModule('/src/features/traffic/ClientResetPanel.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const time = '2026-10-04T00:00:00.123456789Z';
  const result = (id, outcome = 'queued') => ({ client_id: id, outcome, reset_committed: null, usage_present: null, sync: null });
  const task = (id, payload, status = 'queued') => ({ id, kind: 'client.traffic.reset', node_id: null, payload, status, phase: '', progress: 0, created_at: time, updated_at: time });
  let current = task('task / 1', result('client / 1')), deferred = false, finish, failure = false;
  const calls = [];
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (failure) throw new TypeError('transport lost');
    const saved = structuredClone(current);
    const response = () => new Response(JSON.stringify({ ok: true, request_id: 'reset-read', data: saved }), { status: options.method === 'POST' ? 202 : 200 });
    if (deferred) { deferred = false; return new Promise((resolve) => { finish = () => resolve(response()); }); }
    return response();
  };
  const tree = (id) => React.createElement(ApiProvider, { client: restApiClient }, React.createElement(ClientResetPanel, { clientId: id }));
  const text = (v) => typeof v === 'string' ? v : Array.isArray(v) ? v.map(text).join('') : v?.children ? text(v.children) : '';
  const markup = () => text(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((b) => text(b.props.children) === label);
  const click = async (label) => { await act(async () => { await button(label).props.onClick(); }); };
  await act(async () => { renderer = create(tree('client / 1')); });
  assert.equal(calls.length, 0, 'mount must not reset or poll');
  await click('重置 B 本周期');
  assert.deepEqual(calls, [['/api/v1/clients/client%20%2F%201/traffic/reset', { method: 'POST' }]]);
  assert.match(markup(), /task \/ 1|queued|提交未知/);
  assert.doesNotMatch(markup(), /已提交重置/);
  const receipt = { node_id: 'node-1', client_id: 'client / 1', policy_id: 'policy', saved: true, applicability: 'applicable', execution: 'complete', failure_phase: '', recovery: null,
    enforcement: { node_id: 'node-1', revision_id: 'revision', core_type: 'xray', core_boot_id: 'boot', complete: true, core_rebuilt: false, config_replaced: false, actions: [], recorded: [{ scope: { type: 'client', id: 'client / 1' }, allowed: false, reason: 'node_quota_exhausted' }] } };
  current = task('task / 1', { ...result('client / 1', 'completed'), reset_committed: true, usage_present: true, sync: { client_id: 'client / 1', policy_id: 'policy', nodes: [{ node_id: 'node-1', received: receipt }] } }, 'succeeded');
  await click('读取重置 Task');
  assert.deepEqual(calls[1], ['/api/v1/tasks/task%20%2F%201', { method: 'GET' }]);
  assert.match(markup(), /已提交重置|node_quota_exhausted|本次结果不是节点当前状态/);
  assert.doesNotMatch(markup(), /全部节点已放行/);
  assert.equal(calls.length, 2, 'no automatic refresh/poll/reset');
  current.payload.sync.nodes.push({ node_id: 'lost-node', received: null, transport_error: 'eligibility.transport_failed' });
  current.payload.outcome = 'sync_failed'; current.payload.error_code = 'traffic.reset_sync_failed'; current.status = 'failed';
  await click('读取重置 Task');
  assert.match(markup(), /已提交重置|lost-node|保存：未知|eligibility.transport_failed/);
  current.payload.sync = { client_id: 'client / 1', policy_id: '', nodes: [], failure_phase: 'eligibility' };
  await click('读取重置 Task');
  assert.match(markup(), /检查下方 B 策略编辑|空目标不表示全部节点已放行/);
  current.payload = result('different', 'completed');
  await click('读取重置 Task');
  assert.match(markup(), /无法确认本次完整结果/);
  assert.doesNotMatch(markup(), /中心周期：已提交重置/);
  failure = true;
  await click('读取重置 Task');
  assert.match(markup(), /task \/ 1|读取失败/);
  await click('重置 B 本周期');
  assert.match(markup(), /接受与提交结果未知/);
  failure = false; current = task('old-target-task', result('client / 1')); deferred = true;
  await act(async () => { void button('重置 B 本周期').props.onClick(); });
  await act(async () => { renderer.update(tree('second')); });
  await act(async () => { finish(); });
  assert.match(markup(), /second/);
  assert.doesNotMatch(markup(), /old-target-task|已提交重置/);
  current = task('second-task', result('second')); deferred = true;
  await act(async () => { void button('重置 B 本周期').props.onClick(); });
  await act(async () => { renderer.unmount(); finish(); });
  console.log('ClientResetPanel component interactions PASS: explicit POST/GET, true/null/partial facts, failure, target switch and unmount; REST fixtures only');
} finally {
  globalThis.fetch = originalFetch;
  if (renderer) await act(async () => { renderer.unmount(); });
  await vite.close();
}
