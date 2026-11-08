import assert from 'node:assert/strict';
import { fileURLToPath, pathToFileURL } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
const originalDocument = globalThis.document;
const originalURL = [URL.createObjectURL, URL.revokeObjectURL];
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { testDraftExport } = await vite.ssrLoadModule('/src/api/draft-export.test.ts');
  await testDraftExport(assert);
  await runDraftExportPageTest(vite);
  const { DraftExport } = await vite.ssrLoadModule('/src/features/xray/DraftExport.tsx');
  const pending = [], clicked = [], blobs = [], revoked = [];
  const blob = new Blob(['{"big":9007199254740993123}']);
  const makeClient = () => ({ exportNodeDraft: (nodeId, signal, format) => new Promise(resolve => pending.push({ nodeId, signal, format, resolve })) });
  const a = makeClient(), b = makeClient();
  URL.createObjectURL = value => { blobs.push(value); return 'blob:original'; };
  URL.revokeObjectURL = value => revoked.push(value);
  globalThis.document = { createElement: () => ({ click() { clicked.push(this.download); }, remove() {} }), body: { appendChild() {} } };
  const props = (client = a, nodeId = 'A', disabled = false) => ({ client, nodeId, disabled });
  const render = p => React.createElement(DraftExport, p);
  const button = (format = 'json') => renderer.root.findAllByType('button').find(b => b.children.join('') === `Download saved Draft ${format.toUpperCase()}`);
  const start = async (format = 'yaml') => { await act(async () => { button(format).props.onClick(); button(format === 'yaml' ? 'json' : 'yaml').props.onClick(); }); return pending.at(-1); };
  const finish = async (request, error = false) => act(async () => request.resolve(error ? { ok: false, error: { phase: 'fetch', cause: 'backend_error', message: 'old-error', code: 'NOT_FOUND', requestId: 'old-source' } } : { ok: true, value: { blob, filename: `xui-node-draft.${request.format}` } }));
  await act(async () => { renderer = create(render(props())); });
  let request = await start(); assert.equal(pending.length, 1); assert.equal(button().props.disabled, true);
  await finish(request); assert.equal(blobs[0], blob); assert.deepEqual(clicked, ['xui-node-draft.yaml']); assert.equal(request.format, 'yaml'); assert.deepEqual(revoked, ['blob:original']);
  request = await start('json'); await finish(request); assert.equal(clicked.at(-1), 'xui-node-draft.json');
  const clicks = clicked.length;
  // Direct prop transitions also test ABA even without an enclosing remount.
  request = await start(); await act(async () => renderer.update(render(props(a, 'B')))); assert.equal(request.signal.aborted, true);
  await act(async () => renderer.update(render(props()))); await finish(request); assert.equal(clicked.length, clicks);
  request = await start(); await act(async () => renderer.update(render(props(b)))); await act(async () => renderer.update(render(props(a)))); await finish(request, true);
  assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /old-error|old-source/); assert.equal(clicked.length, clicks);
  request = await start(); await act(async () => renderer.unmount()); await finish(request); assert.equal(clicked.length, clicks); assert.equal(request.signal.aborted, true);
  await act(async () => { renderer = create(render(props(a, 'A', true))); });
  assert.equal(button().props.disabled, true); await act(async () => button().props.onClick()); assert.equal(pending.at(-1), request);
  await act(async () => renderer.update(render(props()))); request = await start(); await finish(request, true);
  assert.match(JSON.stringify(renderer.toJSON()), /old-error/);
  await act(async () => renderer.update(render(props(b)))); assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /old-error|old-source/);
  console.log('Draft export API and component: PASS');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.document = originalDocument;
  [URL.createObjectURL, URL.revokeObjectURL] = originalURL;
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
  await vite.close();
}

}

export async function runDraftExportPageTest(vite) {
  const { MemoryRouter, Routes, Route, useNavigate } = await import('react-router-dom');
  const { XrayPage } = await vite.ssrLoadModule('/src/pages/XrayPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  const pending = [], clicked = [], seenBlobs = [];
  const originalDocument = globalThis.document, originalURL = [URL.createObjectURL, URL.revokeObjectURL];
  const saved = { node_id: 'A', draft_version: 1, created_at: '2026-11-01T00:00:00Z', updated_at: '2026-11-01T00:00:00Z', last_applied_revision: '', document: { schema_version: 'xui-draft/v1', inbounds: [], outbounds: [], core: { core_type: '', target_version: '', api_address: '' }, raw_patch: { present: false, value: null } } };
  const ok = value => ({ ok: true, value });
  const nodes = ['A', 'B'].map(id => ({ id, alias: id, host: 'synthetic', sshPort: 22, credentialId: 'synthetic', createdAt: saved.created_at, updatedAt: saved.updated_at }));
  let listResolve, listFailure = false;
  const a = Object.assign(Object.create(unavailableApiClient), { listNodes: async () => ok(nodes), getDraft: async id => ok({ draft: { ...saved, node_id: id }, node_clients: [] }), exportNodeDraft: (id, signal, format) => new Promise(resolve => pending.push({ id, signal, format, resolve })) });
  const b = Object.assign(Object.create(a), { listNodes: () => new Promise(resolve => { listResolve = () => resolve(listFailure ? { ok: false, error: { phase: 'fetch', cause: 'backend_error', message: 'list failure' } } : ok(nodes)); }) });
  let swapClient, navigate, renderer;
  function Harness() {
    const [client, setClient] = React.useState(a); swapClient = setClient; navigate = useNavigate();
    return React.createElement(ApiProvider, { client }, React.createElement(Routes, null,
      React.createElement(Route, { path: '/xray', element: React.createElement(XrayPage) }),
      React.createElement(Route, { path: '/nodes/:nodeId/xray', element: React.createElement(XrayPage) })));
  }
  const button = label => renderer.root.findAllByType('button').find(b => b.children.join('') === label);
  const area = group => renderer.root.findAllByType('textarea').find(a => a.props['aria-label'] === group);
  const texts = () => Object.fromEntries(['inbounds', 'outbounds', 'core', 'raw_patch'].map(g => [g, area(g).props.value]));
  const markup = () => JSON.stringify(renderer.toJSON());
  const download = async () => { await act(async () => { button('Download saved Draft YAML').props.onClick(); }); return pending.at(-1); };
  const blob = new Blob(['{"node_id":"A","draft_version":1}']);
  const finish = async request => act(async () => request.resolve(ok({ blob, filename: `xui-node-draft.${request.format}` })));
  try {
    URL.createObjectURL = b => { seenBlobs.push(b); return 'blob:saved'; }; URL.revokeObjectURL = () => {};
    globalThis.document = { createElement: () => ({ click() { clicked.push(this.download); }, remove() {} }), body: { appendChild() {} } };
    await act(async () => { renderer = create(React.createElement(MemoryRouter, { initialEntries: ['/xray'] }, React.createElement(Harness))); });
    assert.equal(button('Download saved Draft JSON'), undefined);
    await act(async () => navigate('/nodes/A/xray'));
    assert.equal(button('Download saved Draft JSON').props.disabled, false); // persisted unconfigured v1
    for (const [group, value] of Object.entries({ inbounds: 'invalid unsaved JSON', outbounds: '[{"id":"unsaved"}]', core: '{"unsaved":"core"}', raw_patch: '{"present":true,"value":{"unsaved":"raw"}}' })) {
      await act(async () => area(group).props.onChange({ target: { value } }));
    }
    const before = texts(); const statusBefore = markup();
    assert.equal(button('Save Draft').props.disabled, true); assert.equal(button('Download saved Draft JSON').props.disabled, false);
    let request = await download();
    assert.equal(area('inbounds').props.disabled, false);
    const selector = renderer.root.findAllByType('select').find(s => !s.props['aria-label']); assert.equal(selector.props.disabled, false);
    await act(async () => area('core').props.onChange({ target: { value: '{"unsaved":"edited while downloading"}' } }));
    const during = texts(); await finish(request);
    assert.deepEqual(texts(), during); assert.equal(seenBlobs[0], blob); assert.equal(clicked.length, 1);
    assert.match(statusBefore, /Local changes are not saved/); assert.match(markup(), /Local changes are not saved/);
    assert.equal(before.inbounds, texts().inbounds);
    request = await download(); await act(async () => navigate('/nodes/B/xray')); await act(async () => navigate('/nodes/A/xray')); await finish(request);
    assert.equal(clicked.length, 1); assert.equal(request.signal.aborted, true);
    request = await download(); await act(async () => swapClient(b));
    assert.equal(button('Download saved Draft JSON'), undefined); assert.match(markup(), /Loading saved nodes/);
    await finish(request); assert.equal(clicked.length, 1); assert.equal(request.signal.aborted, true);
    listFailure = true; await act(async () => listResolve()); assert.equal(button('Download saved Draft JSON'), undefined); assert.match(markup(), /list failure/);
    await act(async () => swapClient(a)); assert.equal(button('Download saved Draft JSON').props.disabled, false);
    await act(async () => navigate('/nodes/missing/xray')); assert.equal(button('Download saved Draft JSON'), undefined);
    await act(async () => navigate('/nodes/A/xray')); request = await download(); await act(async () => renderer.unmount()); await finish(request); assert.equal(clicked.length, 1);
    console.log('Xray saved Draft download page: PASS (component transport only)');
  } finally {
    if (renderer) await act(async () => renderer.unmount());
    globalThis.document = originalDocument; [URL.createObjectURL, URL.revokeObjectURL] = originalURL;
  }
}
