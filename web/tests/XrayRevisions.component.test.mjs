import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Routes, Route, useNavigate } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { XrayPage } = await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const timestamp = '2026-10-04T01:02:03.123456789Z';
  const nodeId = 'node/alpha ?', secondId = 'node-beta', revisionId = 'revision/explicit ?';
  const calls = [];
  const nodes = [nodeId, secondId].map((id) => ({ id, alias: id, host: 'example.test', ssh_port: 22,
    credential_id: 'credential', created_at: timestamp, updated_at: timestamp }));
  const base = (id) => ({ node_id: id, draft_version: 4, created_at: timestamp, updated_at: timestamp,
    last_applied_revision: 'current-applied', document: { schema_version: 'xui-draft/v1',
      inbounds: [{ id: `${id}-in` }], outbounds: [],
      core: { core_type: 'xray', target_version: `${id}-current`, api_address: '127.0.0.1:19085' },
      raw_patch: { present: false, value: null } } });
  const restored = { ...base(nodeId), draft_version: 5, updated_at: '2026-10-04T02:03:04Z',
    document: { ...base(nodeId).document, inbounds: [], outbounds: [{ id: 'historical-outbound' }],
      core: { core_type: 'xray', target_version: 'historical-target', api_address: '127.0.0.1:19086' },
      raw_patch: { present: true, value: parse('{"big":9007199254740993123,"decimal":2.370}') } } };
  const nodeClients = [{ ClientID: 'current-client', XrayUserStatIdentity: 'current-stable-stat',
    Binding: { NodeID: nodeId, ClientID: 'current-client', InboundIDs: ['current-inbound'], Enabled: true,
      CreatedAt: timestamp, UpdatedAt: timestamp } }];
  const summary = { revision_id: revisionId, node_id: nodeId, draft_version: 2, created_at: timestamp };
  const reply = (data) => new Response(stringify({ ok: true, request_id: 'req-history', data }));
  const failure = () => new Response(JSON.stringify({ ok: false, request_id: 'req-save-failed',
    error: { code: 'INTERNAL_ERROR', message: 'Real save failure', details: { phase: 'update' } } }), { status: 500 });
  let failList = false, failRestore = false, empty = false, deferList = false, deferRestore = false;
  let finishList, finishRestore;
  globalThis.fetch = async (url, options) => {
    calls.push([url, options]);
    if (url === '/api/v1/nodes') return reply(nodes);
    for (const id of [nodeId, secondId]) {
      const path = `/api/v1/nodes/${encodeURIComponent(id)}`;
      if (url === `${path}/draft`) return reply({ draft: base(id), node_clients: id === nodeId ? nodeClients : [] });
      if (url === `${path}/revisions`) {
        assert.deepEqual(options, { method: 'GET' });
        if (deferList) return new Promise((resolve) => { finishList = () => resolve(reply([summary])); });
        return failList ? failure() : reply(empty ? [] : [{ ...summary, node_id: id }]);
      }
      if (url === `${path}/draft/restore`) {
        assert.equal(options.method, 'POST');
        assert.equal(options.body, JSON.stringify({ revision_id: revisionId }));
        if (deferRestore) return new Promise((resolve) => { finishRestore = () => resolve(reply(restored)); });
        return failRestore ? failure() : reply(restored);
      }
      if (url === `${path}/draft/validate`) return reply({ valid: true, findings: [] });
      if (url === `${path}/draft/compile`) return reply({ node_id: id, core_type: 'xray', target_version: 'test', api_address: '127.0.0.1:19085',
        config: {}, json: { old_preview: true }, client_identities: [], inbound_bindings: [], outbound_identities: [],
        warnings: [], validation: { valid: true, findings: [] }, trace: {} });
      if (url === `${path}/draft/diff`) return reply({ node_id: id, status: 'no_applied_revision', changed: null, applied: null,
        current: { node_id: id, draft_version: 4, updated_at: timestamp }, business_changes: [], json_changes: [] });
    }
    throw new Error(`Unexpected request ${url}`);
  };
  let navigate;
  function Navigation() { navigate = useNavigate(); return null; }
  await act(async () => { renderer = create(React.createElement(ApiProvider, { client: restApiClient },
    React.createElement(MemoryRouter, { initialEntries: [`/nodes/${encodeURIComponent(nodeId)}/xray`],
      future: { v7_startTransition: true, v7_relativeSplatPath: true } },
    React.createElement(Navigation), React.createElement(Routes, null,
      React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))))); });
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const select = () => renderer.root.findAllByType('select').find((entry) => entry.props['aria-label'] === 'Historical revision');
  const area = (group) => renderer.root.findAllByType('textarea').find((entry) => entry.props['aria-label'] === group);
  const markup = () => JSON.stringify(renderer.toJSON());
  const click = async (label) => {
    assert.equal(button(label).props.disabled, false, `${label} must be enabled`);
    await act(async () => { await button(label).props.onClick(); });
  };
  const groups = ['inbounds', 'outbounds', 'core', 'raw_patch'];
  const texts = () => groups.map((group) => area(group).props.value);
  assert.equal(calls.some(([url]) => url.includes('revisions') || url.includes('restore')), false);
  await act(async () => { for (const group of groups) area(group).props.onChange({ target: { value: `{invalid ${group}` } }); });
  const local = texts();
  await click('Load revision history');
  assert.deepEqual(texts(), local);
  await act(async () => { select().props.onChange({ target: { value: revisionId } }); });
  assert.deepEqual(texts(), local);
  await click('Restore selected Document');
  assert.match(markup(), /replaces the central saved Document and your local/);
  await click('Cancel restore');
  assert.deepEqual(texts(), local);
  assert.equal(select().props.value, revisionId);
  assert.equal(calls.some(([url]) => url.includes('/restore')), false);
  failList = true;
  await click('Load revision history');
  assert.match(markup(), /Revision history failed|Real save failure/);
  assert.deepEqual(texts(), local);
  assert.equal(select().props.value, revisionId);
  failList = false; failRestore = true;
  await click('Restore selected Document');
  await click('Confirm restore');
  assert.match(markup(), /Draft operation failed|req-save-failed|INTERNAL_ERROR/);
  assert.deepEqual(texts(), local);
  assert.equal(select().props.value, revisionId);
  assert.match(markup(), /Confirm Document restore/);
  failRestore = false;
  await click('Confirm restore');
  for (const group of groups) assert.equal(area(group).props.value, stringify(restored.document[group], null, 2));
  assert.match(markup(), /explicit Push is still required|current-stable-stat|current-applied|2026-10-04T02:03:04Z/);
  assert.doesNotMatch(markup(), /Confirm Document restore/);
  await click('Validate saved Draft');
  await click('Compile saved Draft');
  assert.match(markup(), /Final JSON preview/);
  await click('Restore selected Document');
  await click('Confirm restore');
  assert.doesNotMatch(markup(), /Final JSON preview|Saved Draft validation/);
  await click('Compare saved Draft with last confirmed applied revision');
  assert.match(markup(), /No centrally confirmed applied revision/);
  await click('Restore selected Document');
  await click('Confirm restore');
  assert.doesNotMatch(markup(), /No centrally confirmed applied revision/);
  assert.equal(calls.some(([url]) => /push|apply|clients|traffic/.test(url)), false);
  empty = true;
  await click('Load revision history');
  assert.match(markup(), /No saved revisions/);
  assert.deepEqual(texts(), groups.map((group) => stringify(restored.document[group], null, 2)));
  empty = false; deferList = true;
  let pendingList;
  await act(async () => { pendingList = button('Load revision history').props.onClick(); });
  await act(async () => { navigate(`/nodes/${secondId}/xray`); });
  await act(async () => { finishList(); await pendingList; });
  assert.match(area('core').props.value, /node-beta-current/);
  assert.doesNotMatch(markup(), /revision\/explicit/);
  deferList = false;
  await act(async () => { navigate(`/nodes/${encodeURIComponent(nodeId)}/xray`); });
  await click('Load revision history');
  await act(async () => { select().props.onChange({ target: { value: revisionId } }); });
  await click('Restore selected Document');
  deferRestore = true;
  let pendingRestore;
  await act(async () => { pendingRestore = button('Confirm restore').props.onClick(); });
  await act(async () => { navigate(`/nodes/${secondId}/xray`); });
  await act(async () => { finishRestore(); await pendingRestore; });
  assert.match(area('core').props.value, /node-beta-current/);
  assert.doesNotMatch(markup(), /historical-target/);
  console.log('Xray revision behavior: PASS (simulated REST seam; list/select/cancel/failure preserve all texts and selection; success refreshes/invalidates; old Node responses isolated; no Push).');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
