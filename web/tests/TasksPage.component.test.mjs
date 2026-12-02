import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { renderToStaticMarkup } from 'react-dom/server';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true, hmr: false },
  appType: 'custom',
});

try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { TasksPage, TasksPageView } = await vite.ssrLoadModule(
    '/src/pages/TasksPage.tsx?component-test',
  );
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const task = {
    id: 'task-opaque-1',
    kind: 'node_provision',
    node_id: null,
    status: 'running',
    phase: 'apply',
    progress: 37,
    payload: { target: 'opaque-target', nested: { value: true } },
    created_at: '2026-08-31T01:02:03.000Z',
    updated_at: '2026-08-31T01:03:03.000Z',
  };
  const viewProps = {
    selectedTask: null,
    onSelectTask: () => undefined,
    onCloseDetails: () => undefined,
    onRefresh: () => undefined,
  };

  const readyMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: { loading: false, error: null, data: [task] },
    }),
  );
  for (const heading of [
    '类型',
    '节点',
    '状态',
    '阶段',
    '进度',
    '更新时间',
    '创建时间',
    'ID',
  ]) {
    assert.match(readyMarkup, new RegExp(`<th>${heading}</th>`));
  }
  assert.ok(readyMarkup.indexOf('<th>类型</th>') < readyMarkup.indexOf('<th>ID</th>'));
  assert.match(readyMarkup, /<td>node_provision<\/td>/);
  assert.match(readyMarkup, /<td>—<\/td>/);
  assert.match(readyMarkup, /<td>执行中<\/td>/);
  assert.match(readyMarkup, /<td>应用中<\/td>/);
  assert.match(readyMarkup, />37</);
  assert.match(readyMarkup, /task-opaque-1/);
  assert.doesNotMatch(readyMarkup, /opaque-target|<dt>|Payload/);

  const loadingMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: { loading: true, error: null, data: null },
    }),
  );
  assert.match(loadingMarkup, /正在读取任务…/);

  const failureMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: {
        loading: false,
        data: null,
        error: {
          phase: 'fetch',
          cause: 'backend_error',
          message: 'task read failed',
          code: 'TASK_LIST_FAILED',
          requestId: 'request-task-error',
        },
      },
    }),
  );
  assert.match(failureMarkup, /任务列表读取失败/);
  assert.match(failureMarkup, /task read failed/);
  assert.match(failureMarkup, /刷新/);

  const detailMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: { loading: false, error: null, data: [task] },
      selectedTask: task,
    }),
  );
  for (const field of ['任务 ID', '类型', '节点 ID', '状态', '阶段', '进度', '创建时间', '更新时间']) {
    assert.match(detailMarkup, new RegExp(`<dt>${field}</dt>`));
  }
  assert.match(detailMarkup, /<dt>节点 ID<\/dt><dd>—<\/dd>/);
  assert.match(detailMarkup, /<details><summary>任务原始数据<\/summary><pre class="task-payload">/);
  assert.match(detailMarkup, /opaque-target/);
  assert.match(detailMarkup, /nested/);
  assert.doesNotMatch(detailMarkup, /<dt>target<\/dt>|<dt>global<\/dt>|%|<dt>phases<\/dt>|<dt>logs<\/dt>/);

  const recoveredMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: {
        loading: false,
        error: null,
        data: [{ ...task, progress: 38, updated_at: '2026-08-31T01:04:03.000Z' }],
      },
    }),
  );
  assert.doesNotMatch(recoveredMarkup, /Failed to load tasks|task read failed/);
  assert.match(recoveredMarkup, />38</);

  let shouldRecover = false;
  const client = {
    kind: 'rest',
    getDashboardSummary: async () => ({ ok: true, value: {} }),
    listNodes: async () => ({ ok: true, value: [] }),
    listAvailableKernels: async () => ({ ok: true, value: [] }),
    getNode: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    getXrayConfig: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    listTaskRecords: async () =>
      shouldRecover
        ? { ok: true, value: [task] }
        : {
            ok: false,
            error: {
              phase: 'fetch',
              cause: 'backend_error',
              message: 'task read failed',
            },
          },
    listTasks: async () => ({ ok: true, value: [] }),
    getTask: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    watchTask: () => () => undefined,
  };

  let renderer;
  await act(async () => {
    renderer = create(
      React.createElement(
        ApiProvider,
        { client },
        React.createElement(MemoryRouter, null, React.createElement(TasksPage)),
      ),
    );
  });
  assert.match(JSON.stringify(renderer.toJSON()), /Failed to load tasks|task read failed/);

  shouldRecover = true;
  const refreshButton = renderer.root
    .findAllByType('button')
    .find((button) => button.children.includes('刷新'));
  assert.ok(refreshButton);
  await act(async () => {
    refreshButton.props.onClick();
  });
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /Failed to load tasks|task read failed/);
  assert.match(JSON.stringify(renderer.toJSON()), /task-opaque-1/);
  await act(async () => renderer.unmount());

  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const exactNode = {
    id: 'node/%2F?甲+#', alias: 'exact', host: 'exact.example', ssh_port: 22,
    credential_id: 'cred', created_at: task.created_at, updated_at: task.updated_at,
  };
  const otherNode = { ...exactNode, id: 'other', alias: '另一台机器', host: '2001:db8::4', ssh_port: 2222 };
  const push = { ...task, id: 'push/exact', kind: 'node.push', node_id: exactNode.id, status: 'failed' };
  const unrelated = { ...push, id: 'unrelated', kind: 'node.bootstrap', node_id: otherNode.id };
  const noNode = { ...push, id: 'no-node', node_id: null };
  // Receipt shapes reconstructed from the public examples and production wire.
  const target = '21a9a1869f341085a3403cfd17f35781';
  const requestId = 'xnode-1795952077171421072';
  const apply = { nodeId: exactNode.id, revisionId: target, runningRevisionId: target };
  const nodeRow = { Scope: { Type: 'node', ID: exactNode.id }, Allowed: true };
  const otherScopes = ['inbound', 'client'].map(Type => ({ Scope: { Type, ID: exactNode.id }, Allowed: true }));
  const enforcement = { NodeID: exactNode.id, RevisionID: target, Recorded: [...otherScopes, nodeRow], Complete: true, Actions: null };
  const withReceipt = (id, data, revision = target, ok = true) => ({
    ...push, id, status: ok ? 'succeeded' : 'failed', phase: ok ? 'applied' : 'failed',
    payload: { revision_id: revision, receipt: { request_id: id === 'allowed' ? requestId : `sample-${id}`, ok, data } },
  });
  const allowed = withReceipt('allowed', { apply, enforcement });
  const binding = withReceipt('binding', { apply: { runningRevisionId: '' }, failure_phase: 'binding' }, 'failed-target', false);
  const recovered = withReceipt('recovered', {
    apply: { ...apply, runningRevisionId: 'previous' }, failure_phase: 'apply',
    enforcement: { ...enforcement, RevisionID: 'previous', Recorded: [{ ...nodeRow, Allowed: false }] },
  }, target, false);
  const partialReceipt = {
    ...recovered, id: 'missing-request-id',
    payload: { revision_id: target, receipt: { ok: false, data: recovered.payload.receipt.data } },
  };
  const unproven = [
    ['wrong-revision', { ...enforcement, RevisionID: 'different' }],
    ['wrong-report-node', { ...enforcement, NodeID: otherNode.id }],
    ['other-scopes', { ...enforcement, Recorded: otherScopes }],
    ['wrong-scope-node', { ...enforcement, Recorded: [{ ...nodeRow, Scope: { Type: 'node', ID: otherNode.id } }] }],
    ['no-decision', { ...enforcement, Recorded: [{ Scope: nodeRow.Scope }] }],
  ].map(([id, report]) => withReceipt(id, { apply, enforcement: report }));
  const wrongApply = [
    withReceipt('wrong-apply-node', { apply: { ...apply, nodeId: otherNode.id }, enforcement }),
    withReceipt('wrong-apply-target', { apply: { ...apply, revisionId: 'different' }, enforcement }),
  ];
  const missing = { ...unrelated, id: 'missing-node-task', node_id: 'deleted-node' };
  const records = [missing, unrelated, noNode, push, allowed, binding, recovered, partialReceipt, ...unproven, ...wrongApply];
  const expectedLink = '/nodes?detail=node%2F%252F%3F%E7%94%B2%2B%23';
  const detailPath = '/api/v1/nodes/node%2F%252F%3F%E7%94%B2%2B%23';
  const observedAt = '2026-08-31T01:02:07.123456789Z';
  const section = value => ({ value, duration_ns: '3', error: null });
  const observation = {
    node_id: exactNode.id, received_at: '2026-08-31T01:02:11.987654321Z', request_id: 'saved-input', schema_version: 'snapshot.xui/v1',
    system: section({}), xray: section({}), running_config: section(null), certificates: section([]),
    traffic: section({ node_id: exactNode.id, source: 'persisted_node_counters', node: null, clients: [], inbounds: [], outbounds: [] }),
    runtime_confirmation: section({
      node_id: exactNode.id, observed_at: observedAt, confirmed: true, revision_id: 'node-observed-revision', core_type: 'xray', core_version: '26.7.28', reason: '',
      limits: {
        node_usage_mode: 'sum_in_out', node_quota_bytes: '0', node_cycle_usage: '0', client_eligibilities: [],
        decisions: [{ scope: { type: 'node', id: exactNode.id }, allowed: true, reason: '' }],
      },
    }),
  };
  const calls = [];
  const originalFetch = globalThis.fetch;
  const response = data => new Response(JSON.stringify({ ok: true, request_id: 'fixture', data }));
  const taskLog = { task_id: push.id, sequence: 1, stream: 'system', source: 'node.push', message: '原持久日志', created_at: task.created_at };
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/tasks?limit=20') return response(records.map(record => ({ ...record, kind: 'node.push', node_id: otherNode.id })));
    if (path === '/api/v1/nodes') return response([otherNode, exactNode]);
    if (path === '/api/v1/credentials') return response([]);
    if (path === detailPath) return response({ node: exactNode, observation, read_at: task.updated_at });
    for (const record of records) {
      const recordPath = `/api/v1/tasks/${encodeURIComponent(record.id)}`;
      if (path === recordPath) return response(record);
      if (path === `${recordPath}/events?after=0`) {
        const log = record === push ? `id: 1\nevent: log\ndata: ${JSON.stringify(taskLog)}\n\n` : '';
        return new Response(`event: task\ndata: ${JSON.stringify(record)}\n\n${log}event: end\ndata: {"after":${log ? 1 : 0}}\n\n`, { headers: { 'Content-Type': 'text/event-stream' } });
      }
    }
    throw new Error(`Unexpected request ${options.method} ${path}`);
  };

  try {
    await act(async () => {
      renderer = create(React.createElement(ApiProvider, { client: restApiClient },
        React.createElement(MemoryRouter, { initialEntries: ['/tasks?task_id=unrelated'] },
          React.createElement(Routes, null,
            React.createElement(Route, { path: '/tasks', element: React.createElement(TasksPage) }),
            React.createElement(Route, { path: '/nodes', element: React.createElement(NodesPage) }),
          ),
        ),
      ));
    });
    const links = () => renderer.root.findAllByType('a').filter(link => link.children.includes('查看节点运行确认'));
    const click = async label => act(async () => renderer.root.findAllByType('button').find(button => button.children.includes(label)).props.onClick());
    assert.ok(calls.some(([path]) => path === '/api/v1/tasks/unrelated/events?after=0'));
    assert.equal(links().length, 0);
    const receiptLabel = { 'aria-label': '本次下发结果' };
    assert.equal(renderer.root.findAllByProps(receiptLabel).length, 0);
    const fields = () => {
      const summary = renderer.root.findByProps(receiptLabel);
      const values = summary.findAllByType('dd');
      return Object.fromEntries(summary.findAllByType('dt').map((dt, i) => [dt.children.join(''), values[i].children.join('')]));
    };
    const identity = () => renderer.root.findAllByProps({ 'aria-label': '任务节点' });
    const nodeValues = () => identity()[0].findAllByType('dd').map(dd => dd.children.join(''));
    assert.deepEqual(nodeValues(), [otherNode.alias, '[2001:db8::4]:2222']);
    await click(missing.id);
    assert.equal(identity().length, 0);
    const missingDrawer = renderer.root.findByProps({ role: 'dialog' });
    assert.ok(missingDrawer.findAllByType('p').some(p => p.children.includes('当前节点清单中没有此任务的节点。')));
    assert.ok(missingDrawer.findAllByType('dd').some(dd => dd.children.includes(missing.node_id)));
    assert.equal(missingDrawer.findAllByType('a').find(a => a.children.includes('返回原节点')).props.href, '/nodes?detail=deleted-node');
    await click(noNode.id);
    assert.equal(identity().length, 0);
    assert.ok(calls.some(([path]) => path === '/api/v1/tasks/no-node/events?after=0'));
    assert.equal(links().length, 0);
    await click(binding.id);
    assert.deepEqual(fields(), {
      '下发目标修订': 'failed-target', '节点回执请求 ID': 'sample-binding', '回执失败阶段': '节点绑定',
      '当次实际运行修订': '回执未确认', '节点额度执行判断': '未取得匹配的节点级执行记录',
    });
    await click(allowed.id);
    assert.deepEqual(fields(), {
      '下发目标修订': target, '节点回执请求 ID': requestId, '当次实际运行修订': target,
      '节点额度执行判断': '允许（来自本次回执的节点级执行记录）',
    });
    assert.equal(renderer.root.findByProps({ className: 'task-payload' }).children.join(''), JSON.stringify(allowed.payload, null, 2));
    await click(recovered.id);
    assert.equal(fields()['下发目标修订'], target);
    assert.equal(fields()['当次实际运行修订'], 'previous');
    assert.equal(fields()['节点额度执行判断'], '限制（来自本次回执的节点级执行记录）');
    await click(partialReceipt.id);
    assert.deepEqual(fields(), {
      '下发目标修订': target, '节点回执请求 ID': '未取得', '回执失败阶段': '应用中',
      '当次实际运行修订': 'previous', '节点额度执行判断': '限制（来自本次回执的节点级执行记录）',
    });
    for (const record of unproven) {
      await click(record.id);
      assert.equal(fields()['当次实际运行修订'], target, record.id);
      assert.equal(fields()['节点额度执行判断'], '未取得匹配的节点级执行记录', record.id);
    }
    for (const record of wrongApply) {
      await click(record.id);
      assert.equal(fields()['当次实际运行修订'], '回执未确认', record.id);
      assert.equal(fields()['节点额度执行判断'], '未取得匹配的节点级执行记录', record.id);
    }
    await click(push.id);
    assert.equal(fields()['节点回执请求 ID'], '未取得');
    assert.equal(fields()['当次实际运行修订'], '回执未确认');
    assert.equal(fields()['节点额度执行判断'], '未取得匹配的节点级执行记录');
    assert.deepEqual(nodeValues(), [exactNode.alias, 'exact.example:22']);
    assert.ok(calls.every(([path]) => path.startsWith('/api/v1/tasks') || path === '/api/v1/nodes'));
    const logDetails = renderer.root.findByProps({ className: 'task-log-panel' }).findByType('details');
    assert.equal(logDetails.props.open, undefined);
    assert.equal(logDetails.findByType('summary').children.join(''), '详细日志（1 条）');
    assert.equal(logDetails.findByType('pre').children.join(''), '原持久日志');
    assert.equal(renderer.root.findByProps({ className: 'task-payload' }).children.join(''), JSON.stringify(task.payload, null, 2));
    assert.equal(links().length, 1);
    assert.equal(links()[0].props.href, expectedLink);
    const beforeLink = calls.length;
    await act(async () => links()[0].props.onClick({ button: 0, preventDefault() {} }));
    assert.equal(renderer.root.findByProps({ 'aria-label': '节点已保存详情' }).findByType('h3').children.join(''), `详情 · ${exactNode.id}`);
    const runtime = renderer.root.findByProps({ 'aria-label': '采集时运行确认' });
    assert.equal(runtime.findByType('time').children.join(''), observedAt);
    const [result, , revision] = runtime.findByProps({ className: 'kv' }).findAllByType('dd');
    assert.equal(result.children.join(''), '采集时已确认');
    assert.equal(revision.children.join(''), 'node-observed-revision');
    const afterLink = calls.slice(beforeLink);
    const listedAt = afterLink.findIndex(([path]) => path === '/api/v1/nodes');
    assert.ok(listedAt >= 0 && listedAt < afterLink.findIndex(([path]) => path === detailPath));
    assert.ok(afterLink.some(([path, options]) => path === detailPath && options.cache === 'no-store'));
    const beforeReread = calls.length;
    await click('重读已保存观察');
    assert.deepEqual(calls.slice(beforeReread), [[detailPath, { method: 'GET', cache: 'no-store' }]]);
    assert.ok(calls.every(([, options]) => options.method === 'GET' && options.body === undefined));
  } finally {
    await act(async () => renderer.unmount());
    globalThis.fetch = originalFetch;
  }

  console.log('TasksPage component: exact Task GET/SSE, push receipt and same-node read-only observation PASS');
} finally {
  await vite.close();
}
