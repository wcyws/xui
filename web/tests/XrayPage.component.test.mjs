import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Routes, Route } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { parse, stringify } from 'lossless-json';
import { createServer } from 'vite';

const vite = await createServer({
  root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true },
  optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom',
});
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { XrayPage } = await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const timestamp = '2026-10-03T01:02:03Z';
  const nodeId = 'node/alpha ?';
  const path = `/api/v1/nodes/${encodeURIComponent(nodeId)}/draft`;
  const calls = [];
  const nodes = [{ id: nodeId, alias: 'Alpha', host: 'example.test', ssh_port: 22,
    credential_id: 'credential', created_at: timestamp, updated_at: timestamp }];
  let stored = parse(`{
    "node_id":"${nodeId}","draft_version":4,"created_at":"${timestamp}","updated_at":"${timestamp}",
    "last_applied_revision":"old-applied-id",
    "document":{"schema_version":"xui-draft/v1",
      "inbounds":[{"id":"ib-a","tag":"input","protocol":"vless","port":443,
        "profile_refs":[{"profile_id":"original-profile"}],"protocol_config":{"decryption":"none"},
        "transport":{"Kind":"ws","Raw":null,"WS":{"Host":"keep.test","Path":"/kept","Headers":{"Custom":"Keep"},"AcceptProxyProtocol":false}},
        "security":{"Kind":"none","TLS":null,"Reality":null},"sockopt":{"mark":0,"tcpFastOpen":false},
        "final_mask":{"tcp":[],"udp":[],"quicParams":null},"xmux":{"hKeepAlivePeriod":0}}],
      "outbounds":[{"id":"ob-a","tag":"direct","protocol":"freedom","freedom":{"user_level":0},"mux":{"enabled":false}}],
      "core":{"core_type":"xray","target_version":"explicit","api_address":"127.0.0.1:19085"},
      "raw_patch":{"present":true,"value":{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}}}}
  `);
  const nodeClients = [{ ClientID: 'client-a', XrayUserStatIdentity: 'stable-stat',
    Binding: { NodeID: nodeId, ClientID: 'client-a', InboundIDs: ['ib-a'], Enabled: true,
      CreatedAt: timestamp, UpdatedAt: timestamp } }];
  const runtime = { applied: 'old-applied-id', tasks: [], revisions: [], clients: nodeClients, quota: 42 };
  const runtimeBefore = stringify(runtime);
  const envelope = (data) => ({ ok: true, request_id: 'req-draft', data });
  const response = (body, status = 200) => new Response(stringify(body), { status });
  const backendError = { ok: false, request_id: 'req-failure', error: { code: 'INTERNAL_ERROR',
    message: 'Profile resolver failed', details: { path: 'profile_refs', phase: 'resolve' } } };
  let failSave = false;
  let failRead = false;
  let failCompile = false;
  let finishCompile;
  let deferCompile = false;
  let report = { valid: false, findings: [{ severity: 'error', code: 'model.invalid',
    message: 'model failed', object_id: 'ib-a', object_type: 'inbound', path: 'inbounds[0].tag' }] };
  const compiled = () => ({ node_id: nodeId, core_type: 'xray', target_version: 'explicit',
    api_address: '127.0.0.1:19085', config: { persisted: stored.document.raw_patch.value },
    json: { persisted: stored.document.raw_patch.value },
    client_identities: [{ ClientID: 'client-a', CoreEmail: 'stable-stat' }],
    inbound_bindings: [{ InboundID: 'ib-a', Tag: 'input', Protocol: 'vless', ClientIDs: ['client-a'] }],
    outbound_identities: [{ OutboundID: 'ob-a', Tag: 'direct', Protocol: 'freedom' }],
    warnings: [{ code: 'warning', message: 'keep warning', object_id: 'ib-a', path: 'path-original' }],
    validation: { valid: true, findings: [] }, trace: { 'ib-a': { field: ['/inbounds/0'] } },
  });
  globalThis.fetch = async (url, options) => {
    calls.push([url, options]);
    if (url === '/api/v1/nodes') return response(envelope(nodes));
    if (url === path && options.method === 'GET') {
      return failRead ? response(backendError, 500) : response(envelope({ draft: stored, node_clients: nodeClients }));
    }
    if (url === path && options.method === 'PATCH') {
      if (failSave) return response(backendError, 500);
      const patch = parse(options.body);
      stored = { ...stored, document: { ...stored.document, ...patch },
        draft_version: Number(stored.draft_version) + 1, updated_at: '2026-10-03T02:03:04Z' };
      return response(envelope(stored));
    }
    assert.equal(options.method, 'POST');
    assert.equal(options.body, '{}');
    if (url === `${path}/validate`) return response(envelope(report));
    assert.equal(url, `${path}/compile`);
    if (deferCompile) return new Promise((resolve) => { finishCompile = () => resolve(response(envelope(compiled()))); });
    return failCompile ? response(backendError, 500) : response(envelope(compiled()));
  };
  const mount = async (route = '/xray') => {
    await act(async () => { renderer = create(React.createElement(ApiProvider, { client: restApiClient },
      React.createElement(MemoryRouter, { initialEntries: [route], future: { v7_startTransition: true, v7_relativeSplatPath: true } },
        React.createElement(Routes, null,
          React.createElement(Route, { path: '/xray', element: React.createElement(XrayPage) }),
          React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) }))))); });
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((entry) => entry.children.includes(label));
  const area = (group) => renderer.root.findAllByType('textarea').find((entry) => entry.props['aria-label'] === group);
  const edit = async (group, value) => { await act(async () => { area(group).props.onChange({ target: { value } }); }); };
  const click = async (label) => {
    assert.equal(button(label).props.disabled, false);
    await act(async () => { await button(label).props.onClick(); });
  };
  await mount();
  assert.deepEqual(calls, [['/api/v1/nodes', { method: 'GET' }]]);
  await act(async () => { renderer.root.findAllByType('select').find((entry) => !entry.props['aria-label']).props.onChange({ target: { value: nodeId } }); });
  assert.deepEqual(calls[1], [path, { method: 'GET' }]);
  assert.match(markup(), /Draft workspace|Failed to load Xray config|old-applied-id|stable-stat/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);
  assert.match(area('raw_patch').props.value, /2\.370/);
  assert.match(area('inbounds').props.value, /"Kind"|"Custom"|"original-profile"/);
  assert.doesNotMatch(markup(), /online|region|xrayVersion/);

  await click('Validate saved Draft');
  assert.match(markup(), /Model validation failed/);
  assert.match(markup(), /model.invalid|inbounds\[0\].tag/);
  assert.doesNotMatch(markup(), /Model validation passed/);
  await click('Compile saved Draft');
  assert.match(markup(), /Final JSON preview/);
  assert.match(markup(), /9007199254740993123/);
  assert.match(markup(), /Complete compiler result/);

  const core = area('core').props.value;
  await edit('core', '{');
  assert.match(markup(), /JSON edit error/);
  assert.doesNotMatch(markup(), /Final JSON preview|Model validation passed/);
  assert.equal(button('Save Draft').props.disabled, true);
  const callCount = calls.length;
  await edit('core', core.replace('explicit', 'edited-version'));
  assert.equal(calls.length, callCount);
  // Validating dirty text must read saved Draft with {}, never save it first.
  await click('Validate saved Draft');
  assert.equal(calls.length, callCount + 1);
  assert.equal(calls.at(-1)[0], `${path}/validate`);
  assert.equal(stored.document.core.target_version, 'explicit');

  failSave = true;
  await click('Save Draft');
  assert.match(markup(), /Draft operation failed|INTERNAL_ERROR|req-failure|resolve/);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(markup(), /Local changes are not saved/);
  assert.equal(String(stored.draft_version), '4');
  failSave = false;
  await click('Save Draft');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['core']);
  assert.equal(stored.document.core.target_version, 'edited-version');
  assert.equal(String(stored.draft_version), '5');
  assert.match(markup(), /2026-10-03T02:03:04Z/);
  assert.doesNotMatch(markup(), /Local changes are not saved/);
  assert.equal(stored.last_applied_revision, 'old-applied-id');
  await click('Reload saved Draft');
  assert.deepEqual(calls.at(-1), [path, { method: 'GET' }]);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);

  const inbound = parse(area('inbounds').props.value);
  inbound[0].port = 444;
  const originalTransport = stringify(inbound[0].transport);
  await edit('inbounds', stringify(inbound, null, 2));
  await click('Save Draft');
  assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['inbounds']);
  assert.equal(stringify(stored.document.inbounds[0].transport), originalTransport);
  assert.equal(stored.document.inbounds[0].profile_refs[0].profile_id, 'original-profile');
  assert.equal(stringify(stored.document.raw_patch.value), '{"big":9007199254740993123,"decimal":2.370,"zero":0,"flag":false,"nil":null}');

  for (const rawText of ['{"present":true,"value":null}', '{"present":false,"value":null}',
    '{"present":true,"value":{"big":9007199254740993123,"flag":false,"zero":0,"nil":null}}']) {
    await edit('raw_patch', rawText);
    await click('Save Draft');
    assert.deepEqual(Object.keys(parse(calls.at(-1)[1].body)), ['raw_patch']);
    assert.equal(calls.at(-1)[1].body, `{"raw_patch":${rawText}}`);
    await click('Reload saved Draft');
    assert.equal(stringify(parse(area('raw_patch').props.value)), rawText);
  }
  await edit('outbounds', '[]');
  await click('Save Draft');
  assert.equal(calls.at(-1)[1].body, '{"outbounds":[]}');
  await click('Save Draft');
  assert.equal(calls.at(-1)[1].body, '{}');

  report = { valid: true, findings: [{ severity: 'warning', code: 'warning', message: 'kept warning', path: 'kept.path' }] };
  await click('Validate saved Draft');
  assert.match(markup(), /Model validation passed|kept.path/);
  deferCompile = true;
  let pendingCompile;
  await act(async () => { pendingCompile = button('Compile saved Draft').props.onClick(); });
  assert.equal(renderer.root.findAllByType('select').find((entry) => !entry.props['aria-label']).props.disabled, true);
  assert.equal(area('core').props.disabled, true);
  assert.equal(button('Save Draft').props.disabled, true);
  await act(async () => { finishCompile(); await pendingCompile; });
  deferCompile = false;
  assert.match(markup(), /Final JSON preview/);
  assert.equal(renderer.root.findAllByType('select').find((entry) => !entry.props['aria-label']).props.disabled, false);
  failCompile = true;
  await click('Compile saved Draft');
  assert.match(markup(), /Profile resolver failed/);
  assert.doesNotMatch(markup(), /Final JSON preview/);
  failCompile = false;
  await click('Compile saved Draft');
  assert.match(markup(), /Final JSON preview/);
  await edit('core', '{}');
  assert.doesNotMatch(markup(), /Final JSON preview/);
  failRead = true;
  await click('Reload saved Draft');
  assert.equal(area('core').props.value, '{}');
  assert.match(markup(), /Local changes are not saved/);
  failRead = false;
  await click('Reload saved Draft');
  assert.match(area('core').props.value, /edited-version/);

  assert.equal(stringify(runtime), runtimeBefore);
  assert.equal(stored.last_applied_revision, runtime.applied);
  assert.equal(calls.some(([url]) => /push|revision|clients|traffic|apply/.test(url)), false);
  // A remount on the existing Node route reads persisted values, without browser cache.
  await act(async () => renderer.unmount());
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.match(area('core').props.value, /edited-version/);
  assert.match(area('raw_patch').props.value, /9007199254740993123/);
  assert.match(markup(), /Failed to load Xray config/);
  await act(async () => renderer.unmount());
  stored = { ...stored, document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [],
    core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } } };
  await mount(`/nodes/${encodeURIComponent(nodeId)}/xray`);
  assert.equal(area('inbounds').props.value, '[]');
  assert.equal(area('outbounds').props.value, '[]');
  assert.equal(stringify(parse(area('core').props.value)), '{"core_type":"","target_version":"","api_address":""}');
  assert.equal(stringify(parse(area('raw_patch').props.value)), '{"present":false,"value":null}');
  assert.equal(stringify(runtime), runtimeBefore);
  console.log('XrayPage component behavior: PASS (REST transport simulated; production acceptance belongs to PM)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}
