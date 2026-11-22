import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)),
  server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { ClientBindingPatchPanel } = await vite.ssrLoadModule('/src/features/clients/ClientBindingPatchPanel.tsx');
  const binding = { node_id: 'node', client_id: 'client', inbound_ids: ['second', 'retired', 'first', 'first'], enabled: true,
    created_at: '2026-11-01T01:00:00Z', updated_at: '2026-11-01T01:00:00Z' };
  const patches = [];
  let fail = false;
  const props = { binding, inbounds: [{ id: 'first', tag: 'First' }, { id: 'second', tag: 'Second' }], disabled: false,
    onSave: async patch => { patches.push(structuredClone(patch)); return fail ? { ok: false, error: { code: 'INTERNAL_ERROR' } } : { ok: true, value: { ...binding, ...patch } }; } };
  await act(async () => { renderer = create(React.createElement(ClientBindingPatchPanel, props)); });
  const control = label => renderer.root.findByProps({ 'aria-label': label });
  const button = text => renderer.root.findAllByType('button').find(n => n.children.includes(text));
  const click = async text => { await act(async () => { button(text).props.onClick(); }); };
  await act(async () => { control('修改绑定启用状态').props.onChange({ target: { value: 'false' } }); });
  await click('保存启用状态');
  assert.deepEqual(patches.pop(), { enabled: false });
  assert.equal(control('待保存的入站').findAllByType('li').length, 4);
  await act(async () => { control('移除绑定入站条目 2').props.onClick(); });
  await click('保存绑定入站');
  assert.deepEqual(patches.pop(), { inbound_ids: ['second', 'first', 'first'] });
  fail = true;
  await act(async () => { control('修改绑定启用状态').props.onChange({ target: { value: 'true' } }); });
  await click('保存启用状态');
  assert.equal(control('修改绑定启用状态').props.value, 'true');
  assert.equal(control('待保存的入站').findAllByType('li').length, 3);
  for (let i = 0; i < 3; i++) await act(async () => { control('移除绑定入站条目 1').props.onClick(); });
  await click('保存绑定入站');
  assert.deepEqual(patches.pop(), { inbound_ids: [] });
  await act(async () => { renderer.update(React.createElement(ClientBindingPatchPanel, { ...props, disabled: true })); });
  const before = patches.length;
  await click('保存启用状态');
  assert.equal(patches.length, before);
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  await vite.close();
  delete globalThis.IS_REACT_ACT_ENVIRONMENT;
}
