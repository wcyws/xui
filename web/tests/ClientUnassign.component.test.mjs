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
  const time = '2026-10-04T01:02:03.123456789Z';
  const client = { id: 'client /?#', name: 'Actual Client', email: 'actual@example.test', vless_uuid: 'fixture-vless',
    hy2_auth: 'fixture-auth', xray_user_stat_identity: 'stable-stat', created_at: time, updated_at: time };
  const nodes = ['node /?#', 'node-other'].map((id, i) => ({ id, alias: `Actual Node ${i + 1}`, host: `host${i + 1}.test`,
    ssh_port: 22, credential_id: 'fixture', created_at: time, updated_at: time }));
  const bindings = new Map(nodes.map((n) => [n.id, { node_id: n.id, client_id: client.id, inbound_ids: [], enabled: false, created_at: time, updated_at: time }]));
  const response = (data) => new Response(JSON.stringify({ ok: true, request_id: 'unassign-response', data }));
  const calls = [];
  let failure = false, network = false, deferred = false, finish;
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/nodes') return response(nodes);
    if (path === '/api/v1/clients') return response([client]);
    const unassign = path.match(/^\/api\/v1\/clients\/(.+)\/bindings\/(.+)$/);
    if (unassign) {
      assert.deepEqual(options, { method: 'DELETE' });
      assert.equal(decodeURIComponent(unassign[1]), client.id);
      const nodeId = decodeURIComponent(unassign[2]);
      if (failure) return new Response(JSON.stringify({ ok: false, request_id: 'unassign-sql-error', error: { code: 'INTERNAL_ERROR', message: 'Binding deletion failed' } }), { status: 500 });
      if (network) throw new TypeError('connection lost');
      const complete = () => { bindings.delete(nodeId); return response({ client_id: client.id, affected_node_ids: [nodeId] }); };
      if (deferred) { deferred = false; return new Promise((resolve) => { finish = () => resolve(complete()); }); }
      return complete();
    }
    const draft = path.match(/^\/api\/v1\/nodes\/(.+)\/draft$/);
    if (draft) {
      const id = decodeURIComponent(draft[1]);
      const b = bindings.get(id);
      return response({ draft: { node_id: id, draft_version: 7, document: { schema_version: 'xui-draft/v1',
        inbounds: [{ id: 'inbound', tag: 'VLESS', protocol: 'vless' }], outbounds: [],
        core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } },
        created_at: time, updated_at: time, last_applied_revision: 'retained-applied' },
        node_clients: b ? [{ ClientID: client.id, XrayUserStatIdentity: client.xray_user_stat_identity, Binding: {
          NodeID: id, ClientID: client.id, InboundIDs: b.inbound_ids, Enabled: b.enabled, CreatedAt: time, UpdatedAt: time } }] : [] });
    }
    if (path.endsWith('/traffic-policy')) return response({ client_id: client.id, quota_bytes: 1000, enabled: true, expires_at: null });
    if (path.endsWith('/traffic')) return response({ client_id: client.id, usage: null, watermarks: [] });
    if (path === `/api/v1/clients/${encodeURIComponent(client.id)}`) return response(client);
    assert.fail(`unexpected request ${path}`);
  };
  const mount = (api = restApiClient) => React.createElement(ApiProvider, { client: api }, React.createElement(MemoryRouter, null, React.createElement(ClientsPage)));
  await act(async () => { renderer = create(mount()); });
  const label = (name) => renderer.root.findByProps({ 'aria-label': name });
  const button = (name) => renderer.root.findAllByType('button').find((node) => node.children.join('') === name);
  const text = () => JSON.stringify(renderer.toJSON());
  const click = async (name) => { assert.ok(button(name), name); await act(async () => { await button(name).props.onClick(); }); };
  const change = async (name, value, checked) => { await act(async () => { label(name).props.onChange({ target: { value, checked } }); }); };
  const deletions = () => calls.filter(([, options]) => options.method === 'DELETE');
  const choose = async (nodeId) => { await click('Select'); await change('Saved Node', nodeId); };
  await choose(nodes[0].id);
  assert.ok(label('Persisted Binding').children[0].includes('"enabled": false'));
  await change('Edit display name', 'Unsaved identity name');
  await change('B quota bytes', '777');
  await change('Binding enabled', 'true');
  await change('Inbound inbound', '', true);
  const inputState = () => [label('Exact Client ID').props.value, label('Saved Node').props.value,
    label('Edit display name').props.value, label('B quota bytes').props.value, label('Binding enabled').props.value, label('Inbound inbound').props.checked];
  const before = inputState();
  await click('Unassign from this Node');
  for (const value of [client.id, client.name, client.email, nodes[0].id, nodes[0].alias, nodes[0].host]) assert.ok(text().includes(value));
  assert.ok(!label('Confirm Node unassignment').findAllByType('dd').some((item) => item.children.includes('fixture-auth')));
  await click('Cancel unassignment');
  assert.equal(deletions().length, 0);
  assert.deepEqual(inputState(), before);
  failure = true;
  await click('Unassign from this Node');
  await click('Confirm unassignment');
  assert.equal(deletions().length, 1);
  assert.ok(text().includes('unassign-sql-error'));
  assert.deepEqual(inputState(), before);
  assert.equal(bindings.size, 2);
  network = true; failure = false;
  await click('Confirm unassignment');
  assert.ok(text().includes('result has not been checked'));
  assert.equal(deletions().length, 2);
  assert.deepEqual(inputState(), before);
  network = false;
  await click('Confirm unassignment');
  assert.equal(deletions().length, 3);
  assert.deepEqual(deletions()[2], [`/api/v1/clients/${encodeURIComponent(client.id)}/bindings/${encodeURIComponent(nodes[0].id)}`, { method: 'DELETE' }]);
  assert.deepEqual(inputState(), before);
  assert.equal(renderer.root.findAllByProps({ 'aria-label': 'Persisted Binding' }).length, 0);
  assert.ok(text().includes('Central Binding removed'));
  assert.ok(text().includes('has not been Pushed'));
  assert.equal(bindings.size, 1);
  assert.ok(bindings.has(nodes[1].id));
  assert.equal(button('Unassign from this Node').props.disabled, true);
  await click('Reload saved Binding');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': 'Persisted Binding' }).length, 0);
  await change('Saved Node', nodes[1].id);
  assert.ok(label('Persisted Binding').children[0].includes(nodes[1].id));
  assert.equal(label('Edit display name').props.value, 'Unsaved identity name');
  assert.equal(label('B quota bytes').props.value, '777');

  // A response for a prior Node must not clear the newly selected Node.
  bindings.set(nodes[0].id, { node_id: nodes[0].id, client_id: client.id, inbound_ids: [], enabled: false, created_at: time, updated_at: time });
  deferred = true;
  await click('Unassign from this Node');
  let pending;
  await act(async () => { pending = button('Confirm unassignment').props.onClick(); });
  assert.equal(button('Save Binding').props.disabled, true);
  await change('Saved Node', nodes[0].id);
  await act(async () => { finish(); await pending; });
  assert.ok(label('Persisted Binding').children[0].includes(nodes[0].id));
  assert.ok(!text().includes('Central Binding removed'));

  // An API replacement invalidates the old response for the same target.
  deferred = true;
  await click('Unassign from this Node');
  await act(async () => { pending = button('Confirm unassignment').props.onClick(); });
  await act(async () => { renderer.update(mount(Object.create(restApiClient))); });
  await act(async () => { finish(); await pending; });
  assert.ok(label('Persisted Binding').children[0].includes(nodes[0].id));
  assert.ok(!text().includes('Central Binding removed'));
  assert.equal(button('Save Binding').props.disabled, false);

  // Unmounting similarly makes an outstanding response inert.
  deferred = true;
  await click('Unassign from this Node');
  await act(async () => { pending = button('Confirm unassignment').props.onClick(); });
  await act(async () => { renderer.unmount(); });
  await act(async () => { finish(); await pending; });
  assert.ok(calls.every(([path, options]) => options.method === 'GET' || path.includes('/bindings/')),
    'Unassign must not create Tasks, save identity/Binding/policy, compile or Push');
  console.log('ClientUnassign component: confirmation/cancel, failed and unknown result preserve edits, exact success/reload, other Node, late Node/API/unmount PASS');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
