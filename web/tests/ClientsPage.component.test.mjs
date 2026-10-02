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
  const timestamp = '2026-10-03T01:02:03.123456789Z';
  const nodes = ['node/one', 'node-two'].map((id, i) => ({ id, alias: `Node ${i + 1}`, host: 'example.test', ssh_port: 22,
    credential_id: 'fixture', created_at: timestamp, updated_at: timestamp }));
  const documents = new Map(nodes.map((n, i) => [n.id, { schema_version: 'xui-draft/v1',
    inbounds: [{ id: i ? 'hy2' : 'vless', tag: i ? 'HY2' : 'VLESS', protocol: i ? 'hysteria2' : 'vless' }], outbounds: [],
    core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } }]));
  const identities = new Map();
  const bindings = new Map();
  let failCreate = false, failSave = false, deferSave = false, deferDraft = false, deferIdentity = false;
  let finishSave, finishDraft, finishIdentity;
  const response = (data) => new Response(JSON.stringify({ ok: true, request_id: 'req-readback', data }));
  const failure = (code, status) => new Response(JSON.stringify({ ok: false, request_id: 'req-failure',
    error: { code, message: 'Real operation failed', details: { phase: 'persist' } } }), { status });
  const draftView = (id) => ({ draft: { node_id: id, draft_version: 2, document: documents.get(id),
    created_at: timestamp, updated_at: timestamp, last_applied_revision: 'old-applied' },
    node_clients: [...bindings.values()].filter((b) => b.node_id === id).map((b) => ({ ClientID: b.client_id,
      XrayUserStatIdentity: identities.get(b.client_id).xray_user_stat_identity, Binding: {
        NodeID: b.node_id, ClientID: b.client_id, InboundIDs: b.inbound_ids, Enabled: b.enabled,
        CreatedAt: b.created_at, UpdatedAt: b.updated_at } })) });
  globalThis.fetch = async (path, options) => {
    if (path === '/api/v1/nodes') return response(nodes);
    if (path === '/api/v1/clients') {
      assert.equal(options.method, 'POST');
      const input = JSON.parse(options.body);
      if (failCreate) return failure('INTERNAL_ERROR', 500);
      if (identities.has(input.id)) return failure('CONFLICT', 409);
      const saved = { ...input, created_at: timestamp, updated_at: timestamp };
      identities.set(input.id, saved);
      return response(saved);
    }
    const draft = path.match(/^\/api\/v1\/nodes\/(.+)\/draft$/);
    if (draft) {
      assert.equal(options.method, 'GET');
      const saved = draftView(decodeURIComponent(draft[1]));
      if (deferDraft) { deferDraft = false; return new Promise((resolve) => { finishDraft = () => resolve(response(saved)); }); }
      return response(saved);
    }
    const assignment = path.match(/^\/api\/v1\/clients\/(.+)\/assign$/);
    if (assignment) {
      assert.equal(options.method, 'POST');
      const clientId = decodeURIComponent(assignment[1]);
      const input = JSON.parse(options.body);
      assert.deepEqual(Object.keys(input), ['node_id', 'inbound_ids', 'enabled']);
      if (failSave) return failure('INTERNAL_ERROR', 500);
      const key = JSON.stringify([input.node_id, clientId]);
      const saved = { ...input, client_id: clientId, created_at: bindings.get(key)?.created_at ?? timestamp,
        updated_at: '2026-10-03T02:03:04Z' };
      bindings.set(key, saved);
      if (deferSave) { deferSave = false; return new Promise((resolve) => { finishSave = () => resolve(response(saved)); }); }
      return response(saved);
    }
    const identity = path.match(/^\/api\/v1\/clients\/(.+)$/);
    assert.ok(identity, `unexpected endpoint ${path}`);
    assert.deepEqual(options, { method: 'GET' });
    const saved = identities.get(decodeURIComponent(identity[1]));
    if (deferIdentity) { deferIdentity = false; return new Promise((resolve) => { finishIdentity = () => resolve(response(saved)); }); }
    return saved ? response(saved) : failure('NOT_FOUND', 404);
  };
  const mount = async () => { await act(async () => { renderer = create(React.createElement(ApiProvider, { client: restApiClient },
    React.createElement(MemoryRouter, { initialEntries: ['/clients'], future: { v7_startTransition: true, v7_relativeSplatPath: true } },
      React.createElement(ClientsPage)))); }); };
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.find((n) => ['input', 'select'].includes(n.type) && n.props['aria-label'] === label);
  const edit = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const toggle = async (label, checked) => { await act(async () => { control(label).props.onChange({ target: { checked } }); }); };
  const submit = async (label) => { await act(async () => { await renderer.root.findByProps({ 'aria-label': label }).props.onSubmit({ preventDefault() {} }); }); };
  const button = (label) => renderer.root.findAllByType('button').find((n) => n.children.includes(label));
  const click = async (label) => { await act(async () => { await button(label).props.onClick(); }); };
  const input = { id: 'client/exact ?', name: ' Name ', email: 'display@test', vless_uuid: '11111111-1111-4111-8111-111111111111',
    hy2_auth: 'user-auth', xray_user_stat_identity: 'separate-stat' };
  await mount();
  for (const [label, key] of [['Client ID', 'id'], ['Display name', 'name'], ['Display email', 'email'], ['VLESS UUID', 'vless_uuid'],
    ['HY2 auth', 'hy2_auth'], ['Xray stat identity', 'xray_user_stat_identity']]) await edit(label, input[key]);
  failCreate = true;
  await submit('Create identity');
  assert.match(markup(), /INTERNAL_ERROR|req-failure/);
  assert.equal(control('Display name').props.value, ' Name ');
  assert.equal(identities.size, 0);
  failCreate = false;
  await submit('Create identity');
  assert.deepEqual(identities.get(input.id), { ...input, created_at: timestamp, updated_at: timestamp });
  assert.match(markup(), /separate-stat|client\/exact/);
  await edit('Saved Node', nodes[0].id);
  assert.equal(control('Binding enabled').props.value, '');
  assert.equal(button('Save Binding').props.disabled, true);
  await submit('Save binding');
  assert.equal(bindings.size, 0, 'unspecified Enabled must not become a saved default');
  await toggle('Inbound vless', true);
  await edit('Binding enabled', 'true');
  await submit('Save binding');
  assert.match(markup(), /Central Binding saved; this change has not been Pushed/);
  assert.match(markup(), /02:03:04/);
  assert.equal(renderer.root.findByType('a').props.href, `/nodes/${encodeURIComponent(nodes[0].id)}/xray`);
  await edit('Saved Node', nodes[1].id);
  assert.equal(control('Binding enabled').props.value, '');
  assert.equal(control('Inbound hy2').props.checked, false);
  await edit('Binding enabled', 'false');
  await submit('Save binding');
  assert.deepEqual(bindings.get(JSON.stringify([nodes[1].id, input.id])).inbound_ids, []);
  assert.equal(bindings.get(JSON.stringify([nodes[1].id, input.id])).enabled, false);
  await click('Reload saved Binding');
  assert.match(markup(), /node application has not been checked/);
  assert.doesNotMatch(markup(), /this change has not been Pushed/);
  await edit('Saved Node', nodes[0].id);
  assert.equal(control('Inbound vless').props.checked, true);
  assert.equal(control('Binding enabled').props.value, 'true');
  await edit('Binding enabled', 'false');
  failSave = true;
  await submit('Save binding');
  assert.equal(control('Binding enabled').props.value, 'false');
  assert.equal(control('Inbound vless').props.checked, true);
  assert.match(markup(), /INTERNAL_ERROR|req-failure/);
  assert.doesNotMatch(markup(), /Central Binding saved/);
  failSave = false;
  deferSave = true;
  await act(async () => { void renderer.root.findByProps({ 'aria-label': 'Save binding' }).props.onSubmit({ preventDefault() {} }); });
  await edit('Saved Node', nodes[1].id);
  await act(async () => { finishSave(); });
  assert.equal(control('Binding enabled').props.value, 'false');
  assert.equal(control('Inbound hy2').props.checked, false);
  assert.doesNotMatch(markup(), /Central Binding saved|Inbound vless/);
  deferDraft = true;
  await edit('Saved Node', nodes[0].id);
  await edit('Saved Node', nodes[1].id);
  await act(async () => { finishDraft(); });
  assert.equal(control('Inbound hy2').props.checked, false);
  assert.doesNotMatch(markup(), /Inbound vless/);
  deferIdentity = true;
  await act(async () => { void renderer.root.findByProps({ 'aria-label': 'Read identity' }).props.onSubmit({ preventDefault() {} }); });
  await edit('Exact Client ID', 'missing');
  await act(async () => { finishIdentity(); });
  assert.doesNotMatch(markup(), /Persisted identity|Save Binding/);
  await submit('Read identity');
  assert.match(markup(), /NOT_FOUND|req-failure/);
  await act(async () => { renderer.unmount(); });
  await mount();
  await edit('Exact Client ID', input.id);
  await submit('Read identity');
  await edit('Saved Node', nodes[1].id);
  assert.equal(control('Binding enabled').props.value, 'false');
  assert.equal(control('Inbound hy2').props.checked, false);
  assert.match(markup(), /node application has not been checked/);
  assert.doesNotMatch(markup(), /this change has not been Pushed|old-applied/);
  assert.equal(bindings.size, 2);
  console.log('ClientsPage public interaction test: PASS (HTTP boundary fixtures; persistence/compiler proved separately by production Go integration)');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
