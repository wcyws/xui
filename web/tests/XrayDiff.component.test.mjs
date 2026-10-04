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
  const timestamp = '2026-10-04T01:00:00.123456789Z';
  const nodeId = 'node/compare ?';
  const node2 = 'node-two';
  const path = `/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`;
  const calls = [];
  const nodes = [nodeId, node2].map((id) => ({ id, alias: id, host: 'example.test', ssh_port: 22,
    credential_id: 'fixture-credential', created_at: timestamp, updated_at: timestamp }));
  let stored = { node_id: nodeId, draft_version: 7, created_at: timestamp, updated_at: timestamp,
    last_applied_revision: 'original-applied', document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [],
      core: { core_type: 'xray', target_version: '26.7.28', api_address: '127.0.0.1:19095' }, raw_patch: { present: true, value: null } } };
  const diff = parse(`{"node_id":"${nodeId}","status":"compared",
    "current":{"node_id":"${nodeId}","draft_version":9,"updated_at":"2026-10-04T02:00:00Z"},
    "applied":{"node_id":"${nodeId}","revision_id":"original-applied","draft_version":7,"created_at":"2026-10-03T01:00:00Z"},
    "changed":true,"business_changes":[{"section":"clients","object_id":"fixture-client","operation":"replace","path":"/Name","before":"old","after":"new"}],
    "json_changes":[{"operation":"add","path":"/nil","after":null},{"operation":"remove","path":"/flag","before":false},
      {"operation":"replace","path":"/big","before":9007199254740993123,"after":9007199254740993124},
      {"operation":"replace","path":"/decimal","before":2.370,"after":2.37}]}`);
  let reply = diff;
  let failDiff = false;
  let failRead = false;
  let deferDiff = false;
  let finishDiff;
  let finishSecondRead;
  const response = (data) => new Response(stringify({ ok: true, request_id: 'req-diff', data }), { status: 200 });
  const errorResponse = () => new Response(stringify({ ok: false, request_id: 'req-failure',
    error: { code: 'CONFLICT', message: 'different node history', details: { phase: 'applied_node' } } }), { status: 409 });
  globalThis.fetch = async (url, options) => {
    calls.push([url, options]);
    if (url === '/api/v1/nodes') return response(nodes);
    if (url === path && options.method === 'GET') return failRead ? errorResponse() : response({ draft: stored, node_clients: [] });
    if (url === path && options.method === 'PATCH') {
      stored = { ...stored, draft_version: Number(stored.draft_version) + 1, document: { ...stored.document, ...parse(options.body) } };
      return response(stored);
    }
    if (url === `/api/v1/nodes/${node2}/draft`) {
      return new Promise((resolve) => { finishSecondRead = () => resolve(response({ draft: { ...stored, node_id: node2, last_applied_revision: '' }, node_clients: [] })); });
    }
    assert.equal(url, `${path}/diff`);
    assert.deepEqual(options, { method: 'GET' });
    if (deferDiff) return new Promise((resolve) => { finishDiff = () => resolve(response(reply)); });
    return failDiff ? errorResponse() : response(reply);
  };
  let navigate;
  function Navigation() { navigate = useNavigate(); return null; }
  await act(async () => { renderer = create(React.createElement(ApiProvider, { client: restApiClient },
    React.createElement(MemoryRouter, { initialEntries: [`/nodes/${encodeURIComponent(nodeId)}/xray`], future: { v7_startTransition: true, v7_relativeSplatPath: true } },
      React.createElement(Navigation), React.createElement(Routes, null,
        React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))))); });
  const markup = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const area = (group) => renderer.root.findAllByType('textarea').find((entry) => entry.props['aria-label'] === group);
  const compareLabel = 'Compare saved Draft with last confirmed applied revision';
  const click = async (label) => { assert.equal(button(label).props.disabled, false); await act(async () => { await button(label).props.onClick(); }); };
  const edit = async (group, value) => { await act(async () => { area(group).props.onChange({ target: { value } }); }); };
  const panel = () => renderer.root.findAll((entry) => entry.props['aria-label'] === 'Saved Draft comparison');
  assert.equal(calls.length, 2);
  assert.equal(panel().length, 0);
  const core = area('core').props.value;
  await edit('core', '{');
  const stateBefore = stringify(stored);
  await click(compareLabel);
  assert.equal(calls.length, 3);
  assert.equal(stringify(stored), stateBefore);
  assert.equal(area('core').props.value, '{');
  assert.equal(button('Save Draft').props.disabled, true);
  assert.match(markup(), /JSON edit error|Local changes are not saved/);
  assert.match(markup(), /Business changes|Final JSON changes|fixture-client|\/Name/);
  assert.match(markup(), /9007199254740993123|9007199254740993124|2\.370|missing|null|false/);
  assert.match(markup(), /Current saved draft_version|2026-10-04T02:00:00Z|2026-10-03T01:00:00Z/);
  assert.match(markup(), /Unsaved text is excluded|does not prove the live Node state/);

  failDiff = true;
  await click(compareLabel);
  assert.equal(panel().length, 0);
  assert.match(markup(), /CONFLICT|req-failure|applied_node/);
  assert.equal(area('core').props.value, '{');
  failDiff = false;
  reply = { ...diff, status: 'no_applied_revision', applied: null, changed: null, business_changes: [], json_changes: [] };
  await click(compareLabel);
  assert.match(markup(), /No centrally confirmed applied revision; cannot compare/);
  assert.doesNotMatch(markup(), /No differences in saved input/);
  reply = { ...diff, changed: false, business_changes: [], json_changes: [] };
  await click(compareLabel);
  assert.match(markup(), /No differences in saved input or final JSON/);
  reply = { ...diff, json_changes: [] };
  await click(compareLabel);
  assert.match(markup(), /Saved input differs|No changes in this layer/);
  await edit('core', core.replace('26.7.28', '26.7.29'));
  assert.equal(panel().length, 0);
  await click(compareLabel);
  await click('Save Draft');
  assert.equal(panel().length, 0);
  assert.match(area('core').props.value, /26.7.29/);
  await click(compareLabel);
  await click('Reload saved Draft');
  assert.equal(panel().length, 0);
  await click(compareLabel);
  failRead = true;
  await click('Reload saved Draft');
  assert.equal(panel().length, 0);
  failRead = false;

  deferDiff = true;
  reply = diff;
  let pending;
  await act(async () => { pending = button(compareLabel).props.onClick(); });
  assert.equal(panel().length, 0);
  assert.equal(button(compareLabel).props.disabled, true);
  assert.equal(renderer.root.findByType('select').props.disabled, true);
  await act(async () => { navigate(`/nodes/${node2}/xray`); });
  assert.equal(panel().length, 0);
  await act(async () => { finishDiff(); await pending; });
  assert.equal(panel().length, 0);
  assert.equal(renderer.root.findByType('select').props.disabled, true);
  assert.match(markup(), /Loading saved Draft/);
  await act(async () => { finishSecondRead(); });
  assert.equal(renderer.root.findByType('select').props.disabled, false);
  assert.doesNotMatch(markup(), /Saved Draft comparison|fixture-client|original-applied/);
  assert.match(markup(), /node-two/);
  console.log('Xray Diff component passed: invalid unsaved text preserved, source metadata and lossless two-layer values, explicit states/errors, save/reload/edit invalidation, pending controls, late response after Node switch.');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
