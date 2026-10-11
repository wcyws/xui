import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';
import { fileURLToPath } from 'node:url';
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
  const { testNodeUpdateREST } = await vite.ssrLoadModule('/src/api/node-update.test.ts'); await testNodeUpdateREST(assert);
  const { testNodeCloneREST } = await vite.ssrLoadModule('/src/api/node-clone.test.ts'); await testNodeCloneREST(assert);
  const { testNodeClone } = await vite.ssrLoadModule('/src/features/nodes/NodeClone.test.tsx'); await testNodeClone(assert, create, act);
  const { NodeEdit } = await vite.ssrLoadModule('/src/features/nodes/NodeEdit.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const time = '2026-10-11T00:00:00Z';
  const first = { id: 'node/one?#', alias: 'one', host: 'first', sshPort: 22, credentialId: 'c1', createdAt: time, updatedAt: time };
  const second = { ...first, id: 'node/two', alias: 'two', host: 'second' };
  const credentials = [{ id: 'c1', name: 'first safe', type: 'private_key', updated_at: time }, { id: 'c2', name: 'second safe', type: 'password', updated_at: time }];
  let finish, finishCredentials, delayedCredentials = false, delayed = false, failed = false, saved = [], cancelled = 0, calls = [];
  const response = node => ({ ok: true, value: { ID: node.id, Alias: node.alias, Host: node.host, SSHPort: node.sshPort, CredentialID: node.credentialId, CreatedAt: time, UpdatedAt: time } });
  const api = { kind: 'rest', listCredentials: async () => delayedCredentials ? new Promise(resolve => { finishCredentials = resolve; }) : { ok: true, value: credentials }, updateNode: async (id, patch) => { calls.push([id, patch]); if (delayed) return new Promise(resolve => { finish = resolve; }); return failed ? { ok: false, error: { phase: 'fetch', cause: 'invalid_input', code: 'INVALID_INPUT', requestId: 'literal-failure', message: 'failed' } } : response(first); } };
  const tree = (node = first, client = api) => React.createElement(ApiProvider, { client }, React.createElement(NodeEdit, { node, onSaved: value => saved.push(value), onCancel: () => cancelled++ }));
  const control = label => renderer.root.findByProps({ 'aria-label': label });
  const button = text => renderer.root.findAllByType('button').find(b => b.children.includes(text));
  const change = async (label, value) => act(async () => control(label).props.onChange({ target: { value } }));
  const click = async label => act(async () => button(label).props.onClick());
  const mount = async (node = first, client = api) => act(async () => { renderer = create(tree(node, client)); });
  await mount(); assert.equal(button('保存 Node 修改').props.disabled, true); await click('保存 Node 修改'); assert.equal(calls.length, 0);
  assert.match(JSON.stringify(renderer.toJSON()), /first safe/); assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /secret|username/);
  await change('编辑 Node 名称', 'cancel'); await click('取消 Node 编辑'); assert.equal(cancelled, 1); assert.equal(calls.length, 0);
  await act(async () => renderer.unmount()); await mount();
  await change('编辑 Node 名称', 'literal'); failed = true; await click('保存 Node 修改');
  assert.deepEqual(calls.at(-1), [first.id, { alias: 'literal' }]); assert.equal(control('编辑 Node 名称').props.value, 'literal');
  assert.match(JSON.stringify(renderer.toJSON()), /code:.*INVALID_INPUT/); assert.match(JSON.stringify(renderer.toJSON()), /request_id:.*literal-failure/);
  for (const event of ['cancel', 'target', 'reread', 'api', 'unmount']) {
    await act(async () => renderer.unmount()); await mount(); delayed = true;
    await change('编辑 Node 名称', 'late'); await act(async () => { button('保存 Node 修改').props.onClick(); }); const previous = saved.length;
    if (event === 'cancel') await click('取消 Node 编辑');
    else if (event === 'target') await act(async () => renderer.update(tree(second)));
    else if (event === 'reread') await act(async () => renderer.update(tree({ ...first })));
    else if (event === 'api') await act(async () => renderer.update(tree(first, { ...api })));
    else await act(async () => renderer.unmount());
    await act(async () => finish(response(first))); assert.equal(saved.length, previous); delayed = false;
  }
  for (const event of ['cancel', 'target', 'api', 'unmount']) {
    await act(async () => renderer.unmount()); delayedCredentials = true; await mount();
    const oldFinish = finishCredentials;
    if (event === 'cancel') await click('取消 Node 编辑');
    else if (event === 'target') await act(async () => renderer.update(tree(second)));
    else if (event === 'api') await act(async () => renderer.update(tree(first, { ...api })));
    else await act(async () => renderer.unmount());
    await act(async () => oldFinish({ ok: true, value: [{ ...credentials[0], name: 'stale safe' }] }));
    if (event !== 'unmount') assert.doesNotMatch(JSON.stringify(renderer.toJSON()), /stale safe/);
    delayedCredentials = false;
  }
  await act(async () => renderer.unmount()); await mount(); failed = false; await change('编辑 SSH 地址', 'new'); await change('编辑 SSH 端口', '33'); await change('编辑 SSH 凭据', 'c2'); await click('保存 Node 修改');
  assert.deepEqual(calls.at(-1), [first.id, { host: 'new', ssh_port: 33, credential_id: 'c2' }]); assert.equal(saved.at(-1).ID, first.id);
  console.log('Node edit REST, lifecycle, safe credentials and original Clone checks passed');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
