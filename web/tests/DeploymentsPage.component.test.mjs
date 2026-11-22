import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  optimizeDeps: { noDiscovery: true, include: [] },
  appType: 'custom',
});
const originalFetch = globalThis.fetch;
let renderer;

try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { DeploymentsPage } = await vite.ssrLoadModule('/src/pages/DeploymentsPage.tsx?component-test');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const timestamp = '2026-10-03T01:02:03Z';
  const nodeId = 'node/alpha ?';
  const queuedTask = {
    id: 'task/accepted ?', kind: 'opaque.kind', node_id: nodeId,
    status: 'queued', phase: '', progress: 0,
    payload: { outcome: 'applied', arbitrary: ['preserve', null] },
    created_at: timestamp, updated_at: timestamp,
  };
  const nodes = [nodeId, 'node-beta'].map((id) => ({
    id, alias: id === nodeId ? 'Alpha' : 'Beta', host: 'example.test', ssh_port: 22,
    credential_id: 'credential', created_at: timestamp, updated_at: timestamp,
  }));
  const envelope = (data) => ({ ok: true, request_id: 'request-success', data });
  const response = (body, status = 200) => new Response(JSON.stringify(body), { status });
  const calls = [];
  let finishPush;
  let taskResponse = envelope(queuedTask);
  let taskHttpStatus = 200;
  let failPush = false;
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/nodes') return response(envelope(nodes));
    if (options.method === 'POST') {
      if (failPush) throw new TypeError('lost response');
      return new Promise((resolve) => { finishPush = () => resolve(response(envelope(queuedTask), 202)); });
    }
    assert.equal(path, `/api/v1/tasks/${encodeURIComponent(queuedTask.id)}`);
    return response(taskResponse, taskHttpStatus);
  };
  const mount = async (client) => {
    await act(async () => {
      renderer = create(React.createElement(ApiProvider, { client }, React.createElement(DeploymentsPage)));
    });
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const select = () => renderer.root.findByType('select');
  const click = async (label) => {
    assert.equal(button(label).props.disabled, false);
    await act(async () => { await button(label).props.onClick(); });
  };
  const refresh = async (task) => {
    taskResponse = envelope(task);
    taskHttpStatus = 200;
    await click('刷新');
  };

  await mount(restApiClient);
  assert.match(markup(), /部署记录读取失败/);
  assert.equal(button('下发已保存配置').props.disabled, true);
  assert.deepEqual(calls, [['/api/v1/nodes', { method: 'GET' }]]);
  await act(async () => { select().props.onChange({ target: { value: nodeId } }); });
  assert.equal(calls.length, 1);

  let pendingPush;
  await act(async () => { pendingPush = button('下发已保存配置').props.onClick(); });
  assert.match(markup(), /正在提交下发请求/);
  assert.equal(button('下发已保存配置').props.disabled, true);
  assert.equal(select().props.disabled, true);
  assert.deepEqual(calls[1], [`/api/v1/nodes/${encodeURIComponent(nodeId)}/push`, {
    method: 'POST', headers: { 'Content-Type': 'application/json' }, body: '{}',
  }]);
  await act(async () => { finishPush(); await pendingPush; });
  assert.match(markup(), /下发请求已受理，尚未确认应用成功/);
  assert.doesNotMatch(markup(), /配置已应用/);
  assert.equal(calls.length, 2);
  const fields = renderer.root.findAllByType('dt').map((entry) => entry.children.join(''));
  assert.deepEqual(fields, ['任务 ID', '类型', '节点 ID', '状态', '阶段', '进度', '创建时间', '更新时间', '任务数据']);
  assert.match(markup(), /opaque.kind|arbitrary/);

  // Selection cannot rebind an accepted Task or automatically read/Push.
  await act(async () => { select().props.onChange({ target: { value: 'node-beta' } }); });
  assert.equal(calls.length, 2);
  assert.equal(renderer.root.findAllByType('dd')[2].children.join(''), nodeId);

  await refresh({ ...queuedTask, status: 'succeeded', phase: 'verify' });
  assert.doesNotMatch(markup(), /配置已应用/);
  await refresh({ ...queuedTask, status: 'succeeded', phase: 'applied', progress: 109, node_id: null });
  assert.match(markup(), /配置已应用/);
  assert.equal(renderer.root.findAllByType('dd')[2].children.join(''), '—');
  assert.equal(renderer.root.findAllByType('dd')[5].children.join(''), '109');
  assert.doesNotMatch(markup(), /109%/);

  await refresh({ ...queuedTask, status: 'failed', phase: 'apply' });
  assert.match(markup(), /任务状态：失败，阶段：应用中/);
  assert.doesNotMatch(markup(), /配置已应用/);
  await refresh({ ...queuedTask, status: 'failed', phase: 'unknown' });
  assert.match(markup(), /应用结果未知/);
  assert.doesNotMatch(markup(), /配置已应用/);

  taskResponse = {
    ok: false, request_id: 'req-read-error',
    error: { code: 'TASK_GET_FAILED', message: 'read unavailable', details: { source: 'task-store' } },
  };
  taskHttpStatus = 503;
  await click('刷新');
  assert.match(markup(), /刷新失败，显示上次读取的任务结果/);
  for (const text of ['TASK_GET_FAILED', 'req-read-error', 'task-store', queuedTask.id, '应用结果未知']) {
    assert.ok(markup().includes(text));
  }
  await refresh({ ...queuedTask, status: 'running', phase: 'apply' });
  assert.doesNotMatch(markup(), /TASK_GET_FAILED|刷新失败/);

  failPush = true;
  await click('下发已保存配置');
  assert.match(markup(), /应用结果未知/);
  assert.match(markup(), /Push response is unreachable/);
  assert.equal(calls.filter(([, options]) => options.method === 'POST').length, 2);
  assert.equal(calls.filter(([, options]) => options.method === 'GET').length, 7);
  assert.ok(calls.slice(2, -1).every(([path, options]) =>
    path === `/api/v1/tasks/${encodeURIComponent(queuedTask.id)}` && JSON.stringify(options) === '{"method":"GET"}'));
  await act(async () => { renderer.unmount(); });

  // The original rich history and mock logs remain available on explicit injection.
  const richTasks = (await mockApiClient.listTasks()).value;
  await mount({
    kind: 'mock', listNodes: async () => ({ ok: true, value: [] }),
    listTasks: async () => ({ ok: true, value: richTasks }),
    pushNodeConfig: mockApiClient.pushNodeConfig, getTaskRecord: mockApiClient.getTaskRecord,
  });
  assert.match(markup(), /尚未添加节点/);
  assert.ok(richTasks.length > 0);
  for (const task of richTasks) assert.ok(markup().includes(task.id));
  assert.match(markup(), /任务日志/);
  await act(async () => { renderer.unmount(); });
  renderer = null;
  console.log('DeploymentsPage component test: PASS');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
