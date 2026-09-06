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
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { SystemPage, SystemPageView } = await vite.ssrLoadModule(
    '/src/pages/SystemPage.tsx?component-test',
  );
  const node = {
    id: 'node/alpha',
    alias: 'Alpha',
    host: 'alpha.example',
    sshPort: 22,
    credentialId: 'credential-alpha',
    createdAt: '2026-08-31T01:02:03.000Z',
    updatedAt: '2026-08-31T01:02:03.000Z',
  };
  const kernels = [
    {
      name: 'linux-image-6.1.0-31-amd64',
      version: '6.1.0-31',
      architecture: 'amd64',
    },
    {
      name: 'linux-image-6.1.0-30-arm64',
      version: '6.1.0-30',
      architecture: 'arm64',
    },
  ];
  const readyNodes = { loading: false, error: null, data: [node] };
  const readyKernels = { loading: false, error: null, data: kernels };

  const readyMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: readyNodes,
      kernels: readyKernels,
      selectedNodeId: node.id,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(readyMarkup, /<select[^>]+id="system-node"/);
  assert.match(readyMarkup, /Refresh/);
  assert.match(readyMarkup, /<th>Name<\/th>/);
  assert.match(readyMarkup, /<th>Version<\/th>/);
  assert.match(readyMarkup, /<th>Architecture<\/th>/);
  assert.ok(
    readyMarkup.indexOf('linux-image-6.1.0-31-amd64') <
      readyMarkup.indexOf('linux-image-6.1.0-30-arm64'),
  );
  assert.doesNotMatch(readyMarkup, /Install|Upgrade|Restart|Execute/);

  const emptyMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: { loading: false, error: null, data: [] },
      kernels: { loading: false, error: null, data: null },
      selectedNodeId: '',
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(emptyMarkup, /No nodes registered\./);
  assert.doesNotMatch(emptyMarkup, /system-node|Refresh|kernel-table/);

  const loadingMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: readyNodes,
      kernels: { loading: true, error: null, data: null },
      selectedNodeId: node.id,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(loadingMarkup, /Loading available kernels…/);

  const errorMarkup = renderToStaticMarkup(
    React.createElement(SystemPageView, {
      nodes: readyNodes,
      kernels: {
        loading: false,
        data: null,
        error: {
          phase: 'fetch',
          cause: 'backend_error',
          message: 'kernel list failed',
          code: 'KERNEL_LIST_FAILED',
          requestId: 'request-kernel-error',
          details: { source: 'apt' },
        },
      },
      selectedNodeId: node.id,
      onNodeChange: () => undefined,
      onRefresh: () => undefined,
    }),
  );
  assert.match(errorMarkup, /Failed to load available kernels/);
  assert.match(errorMarkup, /kernel list failed/);

  let kernelCalls = 0;
  const client = {
    kind: 'rest',
    getDashboardSummary: async () => ({ ok: true, value: {} }),
    listNodes: async () => ({ ok: true, value: [node] }),
    listAvailableKernels: async () => {
      kernelCalls += 1;
      return { ok: true, value: kernels };
    },
    getNode: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    getXrayConfig: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    listTasks: async () => ({ ok: true, value: [] }),
    getTask: async () => ({ ok: false, error: { phase: 'unknown', cause: 'unknown', message: 'unused' } }),
    watchTask: () => () => undefined,
  };
  renderToStaticMarkup(
    React.createElement(
      ApiProvider,
      { client },
      React.createElement(SystemPage),
    ),
  );
  assert.equal(kernelCalls, 0);

  console.log('SystemPage component test: PASS');
} finally {
  await vite.close();
}
