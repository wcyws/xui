import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { ClientIdentityEditor } = await vite.ssrLoadModule('/src/features/clients/ClientIdentityEditor.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const timestamp = '2026-10-04T01:02:03.123456789Z';
  const identity = (id) => ({ id, name: `Name ${id}`, email: `${id}@example.com`, vless_uuid: `${id}-vless`,
    hy2_auth: `${id}-hy2`, xray_user_stat_identity: `${id}-stat`, created_at: timestamp, updated_at: timestamp });
  const drafts = { current: new Map() };
  const saved = [];
  const calls = [];
  let mode = 'success', finish;
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    assert.equal(options.method, 'PATCH');
    const id = decodeURIComponent(path.substring('/api/v1/clients/'.length));
    const patch = JSON.parse(options.body);
    assert.deepEqual(Object.keys(patch), ['name', 'email', 'vless_uuid', 'hy2_auth']);
    const response = () => new Response(JSON.stringify({ ok: true, request_id: 'save-id', data: {
      client: { ...identity(id), ...patch, updated_at: '2026-10-04T02:03:04.123456789Z' }, affected_node_ids: ['node-a', 'node-z'],
    } }));
    if (mode === 'conflict') return new Response(JSON.stringify({ ok: false, request_id: 'conflict-id', error: { code: 'CONFLICT', message: 'Identity already exists' } }), { status: 409 });
    if (mode === 'network') throw new TypeError('response lost');
    if (mode === 'invalid') return new Response('untrusted');
    if (mode === 'deferred') return new Promise((resolve) => { finish = () => resolve(response()); });
    return response();
  };
  let client = identity('one'), api = restApiClient;
  const tree = () => React.createElement(ApiProvider, { client: api },
    React.createElement(MemoryRouter, { future: { v7_startTransition: true, v7_relativeSplatPath: true } },
      React.createElement(ClientIdentityEditor, { key: client.id, client, drafts, onSaved: (value) => saved.push(value) })));
  const render = async () => { await act(async () => { if (renderer) renderer.update(tree()); else renderer = create(tree()); }); };
  const control = (label) => renderer.root.findByProps({ 'aria-label': label });
  const edit = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const submit = async () => { await act(async () => { await control('Save Client identity').props.onSubmit({ preventDefault() {} }); }); };
  const markup = () => JSON.stringify(renderer.toJSON());
  await render();
  assert.equal(control('Edit display name').props.value, 'Name one');
  assert.equal(renderer.root.findAllByType('input').length, 4);
  for (const [label, value] of [['Edit display name', 'New name'], ['Edit display email', 'new@example.com'], ['Edit VLESS UUID', 'new-vless'], ['Edit HY2 auth', 'new-hy2']]) await edit(label, value);
  mode = 'conflict'; await submit();
  assert.equal(control('Edit display name').props.value, 'New name');
  assert.match(markup(), /CONFLICT|conflict-id/);
  assert.equal(saved.length, 0);
  mode = 'network'; await submit();
  assert.match(markup(), /save result has not been checked/);
  mode = 'invalid'; await submit();
  assert.match(markup(), /save result has not been checked/);
  assert.equal(calls.length, 3, 'one request per explicit save');
  client = identity('two'); await render();
  assert.equal(control('Edit display name').props.value, 'Name two');
  await edit('Edit display name', 'Two draft');
  client = identity('one'); await render();
  assert.equal(control('Edit display name').props.value, 'New name');
  mode = 'success'; await submit();
  assert.equal(saved.length, 1);
  assert.equal(saved[0].client.xray_user_stat_identity, 'one-stat');
  assert.match(markup(), /Central identity saved|did not Push this save|subsequent node operation has not been checked/);
  assert.deepEqual(renderer.root.findAllByType('a').map((n) => n.props.href), ['/nodes/node-a/xray', '/deployments', '/nodes/node-z/xray', '/deployments']);
  mode = 'deferred'; await edit('Edit display name', 'Late old target');
  await act(async () => { control('Save Client identity').props.onSubmit({ preventDefault() {} }); });
  client = identity('two'); await render();
  await act(async () => { finish(); });
  assert.equal(saved.length, 1, 'late old-target save cannot update page');
  assert.equal(control('Edit display name').props.value, 'Two draft');
  assert.doesNotMatch(markup(), /did not Push this save/);
  await act(async () => { control('Save Client identity').props.onSubmit({ preventDefault() {} }); });
  api = unavailableApiClient; await render();
  await act(async () => { finish(); });
  assert.equal(saved.length, 1, 'late save after API replacement cannot update page');
  api = restApiClient; await render();
  await act(async () => { control('Save Client identity').props.onSubmit({ preventDefault() {} }); });
  await act(async () => { renderer.unmount(); });
  renderer = null;
  await act(async () => { finish(); });
  assert.equal(saved.length, 1, 'unmounted editor cannot update page');
  console.log('ClientIdentityEditor component test: PASS');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
