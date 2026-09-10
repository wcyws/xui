import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { renderToStaticMarkup } from 'react-dom/server';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  appType: 'custom',
});

try {
  const { TasksPageView } = await vite.ssrLoadModule('/src/pages/TasksPage.tsx?component-test');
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
    'Kind',
    'Node',
    'Status',
    'Phase',
    'Progress',
    'Updated at',
    'Created at',
    'ID',
  ]) {
    assert.match(readyMarkup, new RegExp(`<th>${heading}</th>`));
  }
  assert.ok(readyMarkup.indexOf('<th>Kind</th>') < readyMarkup.indexOf('<th>ID</th>'));
  assert.match(readyMarkup, /<td>node_provision<\/td>/);
  assert.match(readyMarkup, /<td>—<\/td>/);
  assert.match(readyMarkup, /<td>running<\/td>/);
  assert.match(readyMarkup, /<td>apply<\/td>/);
  assert.match(readyMarkup, />37</);
  assert.match(readyMarkup, /task-opaque-1/);
  assert.doesNotMatch(readyMarkup, /opaque-target|<dt>|Payload/);

  const loadingMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: { loading: true, error: null, data: null },
    }),
  );
  assert.match(loadingMarkup, /Loading tasks…/);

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
  assert.match(failureMarkup, /Failed to load tasks/);
  assert.match(failureMarkup, /task read failed/);
  assert.match(failureMarkup, /Refresh/);

  const detailMarkup = renderToStaticMarkup(
    React.createElement(TasksPageView, {
      ...viewProps,
      tasks: { loading: false, error: null, data: [task] },
      selectedTask: task,
    }),
  );
  for (const field of [
    'id',
    'kind',
    'node_id',
    'status',
    'phase',
    'progress',
    'payload',
    'created_at',
    'updated_at',
  ]) {
    assert.match(detailMarkup, new RegExp(`<dt>${field}</dt>`));
  }
  assert.match(detailMarkup, /<dt>node_id<\/dt><dd>—<\/dd>/);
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

  console.log('TasksPage component test: PASS');
} finally {
  await vite.close();
}
