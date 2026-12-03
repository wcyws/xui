import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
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
  const { TasksPage } = await vite.ssrLoadModule('/src/pages/TasksPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { mockApiClient } = await vite.ssrLoadModule('/src/api/mockApiClient.ts');
  const timestamp = '2026-10-03T01:02:03Z';
  const nodeId = 'node/alpha ?';
  const queuedTask = {
    id: 'task/accepted ?', kind: 'node.push', node_id: nodeId,
    status: 'queued', phase: '', progress: 0,
    payload: { outcome: 'applied', arbitrary: ['preserve', null] },
    created_at: timestamp, updated_at: timestamp,
  };
  const latestTask = { ...queuedTask, id: 'task/new +&?', kind: 'node.push', node_id: 'node-beta' };
  const appliedTask = { ...latestTask, status: 'succeeded', phase: 'applied', progress: 100 };
  const latestTaskUrl = `/tasks?task_id=${encodeURIComponent(latestTask.id)}`;
  const latestReadPath = `/api/v1/tasks/${encodeURIComponent(latestTask.id)}`;
  const latestEventsPath = `${latestReadPath}/events?after=0`;
  const log = {
    task_id: latestTask.id, sequence: 1, stream: 'system', source: 'node.push',
    message: 'persisted push log', created_at: timestamp,
  };
  const nodes = [nodeId, 'node-beta'].map((id) => ({
    id, alias: id === nodeId ? 'Alpha' : 'Beta', host: 'example.test', ssh_port: 22,
    credential_id: 'credential', created_at: timestamp, updated_at: timestamp,
  }));
  const envelope = (data) => ({ ok: true, request_id: 'request-success', data });
  const response = (body, status = 200) => new Response(JSON.stringify(body), { status });
  const calls = [];
  const digest = 'a'.repeat(64);
  let holdReview = false;
  let releaseReview;
  let finishPush;
  let acceptedTask = queuedTask;
  let recentTasks = [appliedTask, queuedTask];
  let taskResponse = envelope(queuedTask);
  let taskHttpStatus = 200;
  let failPush = false;
  let rejectedPush;
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/nodes') return response(envelope(nodes));
    if (path.endsWith('/push/review')) {
      if (holdReview) await new Promise(resolve => { releaseReview = resolve; });
      const id = decodeURIComponent(path.split('/')[4]);
      return response(envelope({ node_id: id, core_type: 'xray', target_version: '26.7.28', digest,
        json: { target: id, counter: 9007199254740992 } }));
    }
    if (options.method === 'POST') {
      assert.equal(path, `/api/v1/nodes/${encodeURIComponent(rejectedPush ? nodeId : acceptedTask.node_id)}/push/confirm`);
      assert.deepEqual(JSON.parse(options.body), { digest });
      if (failPush) throw new TypeError('lost response');
      if (rejectedPush) return response(rejectedPush, 503);
      return new Promise((resolve) => { finishPush = () => resolve(response(envelope(acceptedTask), 202)); });
    }
    if (path === '/api/v1/tasks?limit=20') return response(envelope(recentTasks));
    if (path === latestReadPath) return response(envelope(appliedTask));
    if (path === latestEventsPath) {
      return new Response(`id: 1\nevent: log\ndata: ${JSON.stringify(log)}\n\nevent: end\ndata: {"after":1}\n\n`, {
        headers: { 'Content-Type': 'text/event-stream' },
      });
    }
    assert.equal(path, `/api/v1/tasks/${encodeURIComponent(queuedTask.id)}`);
    return response(taskResponse, taskHttpStatus);
  };
  const mount = async (client, path = '/deployments') => {
    await act(async () => {
      renderer = create(React.createElement(ApiProvider, { client },
        React.createElement(MemoryRouter, { initialEntries: [path] },
          React.createElement(Routes, null,
            React.createElement(Route, { path: '/deployments', element: React.createElement(DeploymentsPage) }),
            React.createElement(Route, { path: '/tasks', element: React.createElement(TasksPage) }),
          ),
        ),
      ));
    });
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const link = (label) => renderer.root.findAllByType('a').find((entry) => entry.children.includes(label));
  const originalTaskLink = '查看原任务详情与日志';
  const select = () => renderer.root.findByType('select');
  const follow = async (label) => {
    await act(async () => { link(label).props.onClick({ button: 0, preventDefault() {} }); });
  };
  const click = async (label) => {
    assert.equal(button(label).props.disabled, false);
    await act(async () => { await button(label).props.onClick(); });
  };
  const refresh = async (task) => {
    taskResponse = envelope(task);
    taskHttpStatus = 200;
    await click('刷新');
  };

  const prepare = () => click('核对下发配置');
  const confirm = () => click('确认应用到此节点');
  await mount(restApiClient, `/deployments?node_id=${encodeURIComponent(nodeId)}`);
  assert.equal(select().props.value, nodeId);
  assert.equal(button('核对下发配置').props.disabled, false);
  assert.equal(calls.some(([, options]) => options.method === 'POST'), false);
  await act(async () => renderer.unmount());
  await mount(restApiClient, '/deployments?node_id=missing');
  assert.equal(select().props.value, '');
  assert.equal(button('核对下发配置'), undefined);
  assert.match(markup(), /不在当前已保存列表/);
  assert.equal(calls.some(([, options]) => options.method === 'POST'), false);
  await act(async () => renderer.unmount());
  calls.length = 0;

  await mount(restApiClient);
  assert.doesNotMatch(markup(), /部署记录读取失败/);
  assert.equal(link('任务记录').props.href, '/tasks');
  assert.equal(link(originalTaskLink), undefined);
  assert.equal(button('核对下发配置'), undefined);
  assert.deepEqual(calls, [['/api/v1/nodes', { method: 'GET' }]]);
  await act(async () => { select().props.onChange({ target: { value: nodeId } }); });
  const change = value => act(async () => { select().props.onChange({ target: { value } }); });
  holdReview = true;
  let oldReview;
  await act(async () => { oldReview = button('核对下发配置').props.onClick(); });
  await change('node-beta');
  await change(nodeId);
  await act(async () => { releaseReview(); await oldReview; });
  assert.equal(button('确认应用到此节点'), undefined);
  holdReview = false;
  await prepare();
  await click('取消下发');
  assert.equal(calls.some(([, o]) => o.method === 'POST'), false);
  await prepare();
  let pendingPush;
  await act(async () => { pendingPush = button('确认应用到此节点').props.onClick(); });
  assert.match(markup(), /正在提交下发请求/);
  assert.equal(button('确认应用到此节点').props.disabled, true);
  await act(async () => { finishPush(); await pendingPush; });
  assert.match(markup(), /下发请求已受理，尚未确认应用成功/);
  assert.doesNotMatch(markup(), /配置已应用/);
  assert.equal(link(originalTaskLink).props.href, `/tasks?task_id=${encodeURIComponent(queuedTask.id)}`);
  assert.equal(calls.filter(([, o]) => o.method === 'POST').length, 1);
  const fields = renderer.root.findAllByType('dt').map((entry) => entry.children.join(''));
  assert.deepEqual(fields, ['任务 ID', '类型', '节点 ID', '状态', '阶段', '进度', '创建时间', '更新时间', '任务数据']);
  assert.match(markup(), /opaque.kind|arbitrary/);

  // Selection cannot rebind an accepted Task or automatically read/Push.
  await act(async () => { select().props.onChange({ target: { value: 'node-beta' } }); });
  assert.equal(calls.filter(([, o]) => o.method === 'POST').length, 1);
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
  acceptedTask = latestTask;
  await prepare();
  await confirm();
  assert.match(markup(), /应用结果未知/);
  assert.match(markup(), /Push response is unreachable/);
  assert.doesNotMatch(markup(), /中心没有为这次请求创建下发任务/);
  assert.equal(calls.filter(([, options]) => options.method === 'POST').length, 2);
  assert.equal(calls.filter(([path]) => path === `/api/v1/tasks/${encodeURIComponent(queuedTask.id)}`).length, 6);
  assert.equal(link(originalTaskLink).props.href, `/tasks?task_id=${encodeURIComponent(queuedTask.id)}`);

  failPush = false;
  acceptedTask = latestTask;
  await prepare();
  await act(async () => { pendingPush = button('确认应用到此节点').props.onClick(); });
  assert.equal(link(originalTaskLink).props.href, `/tasks?task_id=${encodeURIComponent(queuedTask.id)}`);
  await act(async () => { finishPush(); await pendingPush; });
  assert.equal(link(originalTaskLink).props.href, latestTaskUrl);
  assert.equal(link('任务记录').props.href, '/tasks');

  const navigationStart = calls.length;
  await follow(originalTaskLink);
  assert.equal(renderer.root.findByProps({ role: 'dialog' }).props['aria-label'], `任务详情 ${latestTask.id}`);
  assert.ok(markup().includes(log.message));
  await act(async () => { renderer.unmount(); });

  await mount(restApiClient);
  assert.doesNotMatch(markup(), /部署记录读取失败/);
  assert.equal(link('任务记录').props.href, '/tasks');
  assert.equal(link(originalTaskLink), undefined);
  await follow('任务记录');
  assert.match(markup(), /下发节点配置/);
  assert.equal(renderer.root.findAllByProps({ role: 'dialog' }).length, 0);
  await act(async () => { button(latestTask.id).props.onClick(); });
  assert.equal(renderer.root.findByProps({ role: 'dialog' }).props['aria-label'], `任务详情 ${latestTask.id}`);
  assert.ok(markup().includes(log.message));
  await act(async () => { renderer.unmount(); });

  recentTasks = [queuedTask];
  await mount(restApiClient, latestTaskUrl);
  assert.equal(button(latestTask.id), undefined);
  assert.equal(renderer.root.findByProps({ role: 'dialog' }).props['aria-label'], `任务详情 ${latestTask.id}`);
  const navigationCalls = calls.slice(navigationStart);
  assert.equal(navigationCalls.length, 13);
  assert.ok(navigationCalls.every(([, { method }]) => method === 'GET'));
  assert.equal(navigationCalls.filter(([path]) => path === '/api/v1/nodes').length, 4);
  for (const readPath of ['/api/v1/tasks?limit=20', latestReadPath, latestEventsPath]) {
    assert.equal(navigationCalls.filter(([path]) => path === readPath).length, 3);
  }
  await act(async () => { renderer.unmount(); });

  const returnLabel = '返回该节点校验已保存草稿';
  rejectedPush = { ok: false, request_id: 'original-503', error: { code: 'UNAVAILABLE', message: '下发暂不可用' } };
  await mount(restApiClient, `/deployments?node_id=${encodeURIComponent(nodeId)}`);
  await prepare();
  await confirm();
  assert.match(markup(), /下发请求被拒绝.*original-503/);
  assert.doesNotMatch(markup(), /中心没有为这次请求创建下发任务/);
  assert.equal(link(returnLabel), undefined);

  rejectedPush = { ...rejectedPush, request_id: 'prerequisites-503', error: {
    ...rejectedPush.error, details: { reason: 'sing_box_push_prerequisites' },
  } };
  const prerequisiteStart = calls.length;
  await prepare();
  await confirm();
  assert.match(markup(), /prerequisites-503.*中心没有为这次请求创建下发任务/);
  assert.equal(link(returnLabel).props.href, `/nodes/${encodeURIComponent(nodeId)}/xray`);
  await act(async () => { select().props.onChange({ target: { value: 'node-beta' } }); });
  assert.equal(link(returnLabel), undefined);
  assert.doesNotMatch(markup(), /中心没有为这次请求创建下发任务/);
  assert.equal(calls.slice(prerequisiteStart).filter(([, options]) => options.method === 'POST').length, 1);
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
