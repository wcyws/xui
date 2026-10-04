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
  const { ClientsPage } = await vite.ssrLoadModule('/src/pages/ClientsPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const timestamp = '2026-10-04T01:02:03.123456789Z';
  const identity = (id) => ({ id, name: `Name ${id}`, email: `${id}@example.com`, vless_uuid: `${id}-private-vless`,
    hy2_auth: `${id}-private-hy2`, xray_user_stat_identity: `${id}-stat`, created_at: timestamp, updated_at: timestamp });
  const identities = new Map(['one', 'two'].map((id) => [id, identity(id)]));
  const response = (data) => new Response(JSON.stringify({ ok: true, request_id: 'delete-response', data }));
  const failure = (code, status) => new Response(JSON.stringify({ ok: false, request_id: 'safe-request-id', error: { code, message: 'Safe operation failed' } }), { status });
  let mode = 'success', failList = false, finish;
  const deletes = [];
  globalThis.fetch = async (path, options) => {
    if (path === '/api/v1/clients') return failList ? failure('UNAVAILABLE', 503) : response([...identities.values()]);
    if (path === '/api/v1/nodes') return response([{ id: 'node/a', alias: 'Node A', host: 'localhost', ssh_port: 22, credential_id: 'test', created_at: timestamp, updated_at: timestamp }]);
    if (path.endsWith('/traffic-policy')) return response({ client_id: decodeURIComponent(path.split('/')[4]), quota_bytes: 999, enabled: true, expires_at: null });
    if (path.endsWith('/traffic')) return response({ client_id: decodeURIComponent(path.split('/')[4]), usage: null, watermarks: [] });
    if (path.endsWith('/draft')) return response({ draft: { node_id: 'node/a', draft_version: 1,
      document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [], core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } },
      created_at: timestamp, updated_at: timestamp, last_applied_revision: '' }, node_clients: [] });
    assert.match(path, /^\/api\/v1\/clients\//);
    const id = decodeURIComponent(path.substring('/api/v1/clients/'.length));
    if (options.method === 'GET') return identities.has(id) ? response(identities.get(id)) : failure('NOT_FOUND', 404);
    assert.deepEqual(options, { method: 'DELETE' });
    deletes.push(id);
    if (mode === 'failure') return failure('INTERNAL_ERROR', 500);
    if (mode === 'network') throw new TypeError('response lost');
    if (mode === 'invalid') return new Response('untrusted');
    const complete = () => { identities.delete(id); return response({ client_id: id, affected_node_ids: id === 'one' ? ['node/a', 'node-z'] : [] }); };
    if (mode === 'deferred') return new Promise((resolve) => { finish = () => resolve(complete()); });
    return complete();
  };
  let api = restApiClient;
  const tree = () => React.createElement(ApiProvider, { client: api },
    React.createElement(MemoryRouter, { future: { v7_startTransition: true, v7_relativeSplatPath: true } }, React.createElement(ClientsPage)));
  const render = async () => { await act(async () => { if (renderer) renderer.update(tree()); else renderer = create(tree()); }); };
  const control = (label) => renderer.root.findByProps({ 'aria-label': label });
  const button = (label) => renderer.root.findAllByType('button').find((n) => n.children.join('') === label);
  const click = async (label) => { await act(async () => { await button(label).props.onClick(); }); };
  const select = async (id) => { await act(async () => { await control(`Select Client ${id}`).props.onClick(); }); };
  const edit = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const markup = () => JSON.stringify(renderer.toJSON());
  await render();
  assert.equal(button('Delete Client'), undefined, 'only a read identity can be deleted');
  await edit('Display name', 'Create draft preserved');
  await select('two'); await edit('Edit display name', 'Two unsaved identity');
  await select('one'); await edit('Edit display name', 'One unsaved identity');
  await edit('B quota bytes', '123');
  await edit('Saved Node', 'node/a'); await edit('Binding enabled', 'false');
  await click('Delete Client');
  // The confirmation includes only identifying fields, never protocol credentials.
  const confirmationText = (node) => typeof node === 'string' ? node : node.children.map(confirmationText).join(' ');
  assert.match(confirmationText(control('Confirm Client deletion')), /one.*Name one.*one@example.com/);
  assert.doesNotMatch(confirmationText(control('Confirm Client deletion')), /private-vless|private-hy2/);
  assert.match(markup(), /all its node Bindings|history.*retained|explicit Push/);
  await click('Cancel deletion'); assert.equal(deletes.length, 0);
  await click('Delete Client'); mode = 'failure'; await click('Confirm deletion');
  assert.equal(control('Edit display name').props.value, 'One unsaved identity');
  assert.equal(control('B quota bytes').props.value, '123');
  assert.equal(control('Binding enabled').props.value, 'false');
  assert.match(markup(), /INTERNAL_ERROR|safe-request-id/);
  mode = 'network'; await click('Confirm deletion');
  assert.match(markup(), /deletion result has not been checked/);
  mode = 'invalid'; await click('Confirm deletion');
  assert.match(markup(), /deletion result has not been checked/);
  mode = 'success'; failList = true; await click('Confirm deletion');
  assert.match(markup(), /Central identity deleted.*did not Push.*has not been checked/);
  assert.match(markup(), /UNAVAILABLE|safe-request-id/);
  assert.equal(control('Exact Client ID').props.value, '');
  assert.equal(control('Display name').props.value, 'Create draft preserved');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': 'Edit display name' }).length, 0);
  assert.deepEqual(renderer.root.findAllByType('a').map((n) => n.props.href), ['/nodes/node%2Fa/xray', '/deployments', '/nodes/node-z/xray', '/deployments']);
  failList = false; await click('Refresh Clients');
  assert.equal(button('Delete Client'), undefined, 'list refresh must not select another identity');
  identities.set('one', { ...identity('one'), name: 'Recreated one' });
  await click('Refresh Clients'); await select('one');
  assert.equal(control('Edit display name').props.value, 'Recreated one', 'deleted target cache must be removed');
  await select('two'); assert.equal(control('Edit display name').props.value, 'Two unsaved identity', 'other identity cache retained');
  await click('Delete Client'); await click('Confirm deletion');
  assert.match(markup(), /No Bindings at this deletion/);

  // A pending deletion may finish after the user has selected a different identity.
  identities.set('two', identity('two')); await click('Refresh Clients'); await select('one');
  mode = 'deferred'; await click('Delete Client');
  const beforeSubmit = deletes.length;
  await act(async () => { const submit = button('Confirm deletion').props.onClick; submit(); submit(); });
  assert.equal(button('Confirm deletion').props.disabled, true);
  assert.equal(deletes.length, beforeSubmit + 1, 'duplicate confirmation is blocked');
  await select('two'); await edit('Edit display name', 'New target input');
  await act(async () => { finish(); });
  assert.equal(deletes.length, beforeSubmit + 1);
  assert.equal(control('Edit display name').props.value, 'New target input');
  assert.doesNotMatch(markup(), /Central identity deleted/);
  await click('Delete Client');
  await act(async () => { button('Confirm deletion').props.onClick(); });
  api = unavailableApiClient; await render();
  await act(async () => { finish(); });
  assert.equal(control('Edit display name').props.value, 'New target input');
  assert.doesNotMatch(markup(), /Central identity deleted/);
  api = restApiClient; identities.set('two', identity('two')); await render();
  await click('Delete Client');
  await act(async () => { button('Confirm deletion').props.onClick(); });
  await act(async () => { renderer.unmount(); }); renderer = null;
  await act(async () => { finish(); });
  console.log('Client DELETE page confirmation, preservation and isolation: PASS');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
