import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { renderToStaticMarkup } from 'react-dom/server';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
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
  assert.ok(readyMarkup.indexOf('<th>Kind</th>') < readyMarkup.indexOf('<th>ID</th>'));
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
  for (const field of ['任务 ID', '类型', '节点 ID', '状态', '阶段', '进度', '任务数据', '创建时间', '更新时间']) {
    assert.match(detailMarkup, new RegExp(`<dt>${field}</dt>`));
  }
  assert.match(detailMarkup, /<dt>节点 ID<\/dt><dd>—<\/dd>/);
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
  renderer.unmount();

  console.log('TasksPage component test: PASS');
} finally {
  await vite.close();
}
