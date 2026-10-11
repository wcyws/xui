import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
  const { testNodeDeleteREST } = await vite.ssrLoadModule('/src/api/node-delete.test.ts');
  await testNodeDeleteREST(assert);
  const { NodeDelete } = await vite.ssrLoadModule('/src/features/nodes/NodeDelete.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const node = { id: 'exact/Node %2F', alias: 'chosen Node', host: '127.0.0.1', sshPort: 9 };
  const events = [], calls = [];
  let finish, mode = 'failure';
  const failure = { ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'CONFLICT', requestId: 'original-409', message: 'node is in use' } };
  const api = { kind: 'rest', deleteNode: async id => {
    calls.push(id);
    if (mode === 'pending') return new Promise(resolve => { finish = resolve; });
    if (mode === 'unknown') return { ok: false, error: { phase: 'network', cause: 'unreachable', message: 'lost' } };
    return mode === 'failure' ? failure : { ok: true, value: { id } };
  } };
  const tree = (client = api, target = node, blocked = false, refreshKey = 0) => React.createElement(ApiProvider, { client }, React.createElement(NodeDelete, {
    node: target, blocked, refreshKey,
    onDeleted: id => events.push(['deleted', id]), onUnchecked: () => events.push(['unchecked']),
    onPendingChange: (id, pending) => events.push(['pending', id, pending]),
    onCancel: () => events.push(['cancel']), onReread: () => events.push(['reread']),
  }));
  const button = text => renderer.root.findAllByType('button').find(b => b.children.includes(text));
  const markup = () => JSON.stringify(renderer.toJSON());
  const click = async text => act(async () => { await button(text).props.onClick(); });
  await act(async () => { renderer = create(tree()); });
  for (const expected of ['exact/Node %2F', 'chosen Node', '127.0.0.1', '9']) assert.ok(markup().includes(expected));
  await click('取消 Node 删除'); assert.equal(calls.length, 0);
  await click('确认删除此 Node'); assert.deepEqual(calls, [node.id]);
  assert.match(markup(), /original-409|CONFLICT/);
  assert.ok(button('确认删除此 Node')); mode = 'success'; await click('确认删除此 Node');
  assert.equal(calls.length, 2); assert.ok(events.some(e => e[0] === 'deleted'));
  await act(async () => renderer.unmount()); await act(async () => { renderer = create(tree()); });
  mode = 'unknown'; await click('确认删除此 Node'); const count = calls.length;
  assert.equal(button('确认删除此 Node').props.disabled, true);
  await click('确认删除此 Node'); assert.equal(calls.length, count);
  await click('重读 Node 列表核清结果'); assert.equal(calls.length, count);
  for (const invalidate of ['cancel', 'refresh', 'target', 'api', 'unmount']) {
    await act(async () => renderer.unmount()); await act(async () => { renderer = create(tree()); });
    mode = 'pending'; const start = calls.length;
    await act(async () => { button('确认删除此 Node').props.onClick(); button('确认删除此 Node').props.onClick(); });
    assert.equal(calls.length, start + 1);
    const previous = events.length;
    if (invalidate === 'cancel') await click('取消 Node 删除');
    else if (invalidate === 'refresh') await act(async () => renderer.update(tree(api, node, false, 1)));
    else if (invalidate === 'target') await act(async () => renderer.update(tree(api, { ...node, id: 'other' })));
    else if (invalidate === 'api') await act(async () => renderer.update(tree({ ...api })));
    else await act(async () => renderer.unmount());
    assert.equal(events.slice(previous).some(e => e[0] === 'pending' && e[2] === false), false);
    await act(async () => finish(failure));
    assert.deepEqual(events.at(-1), ['pending', node.id, false]);
    if (invalidate !== 'unmount') assert.doesNotMatch(markup(), /original-409/);
  }
  await act(async () => { renderer = create(tree(api, node, true)); });
  const before = calls.length; await click('确认删除此 Node'); assert.equal(calls.length, before);
  await act(async () => renderer.unmount());
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const time = '2026-10-11T00:00:00Z';
  const target = { ...node, credentialId: 'credential', createdAt: time, updatedAt: time };
  const survivor = { ...target, id: 'survivor', alias: 'keep' };
  let pageNodes = [target, survivor], deleteResolve, saveResolve, failList = false;
  const pageCalls = [];
  const pageApi = { kind: 'rest',
    listNodes: async () => failList ? { ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'UNAVAILABLE', message: 'list failed after commit' } } : { ok: true, value: [...pageNodes] },
    listCredentials: async () => ({ ok: true, value: [{ id: 'credential', name: 'safe', type: 'password', updated_at: time }] }),
    updateNode: async id => { pageCalls.push(['save', id]); return new Promise(resolve => { saveResolve = resolve; }); },
    deleteNode: async id => { pageCalls.push(['delete', id]); return new Promise(resolve => { deleteResolve = resolve; }); },
    getNodeQuota: async id => { pageCalls.push(['quota', id]); return { ok: true, value: { node_id: id, quota_bytes: 7, node_usage_mode: 'sum_in_out' } }; },
    getNodeTraffic: async id => ({ ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'UNAVAILABLE', message: 'fixture traffic' } }),
  };
  await act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: pageApi }, React.createElement(NodesPage)))); });
  const exactButton = text => renderer.root.findAllByType('button').find(b => b.children.join('') === text);
  const change = async (label, value) => act(async () => renderer.root.findByProps({ 'aria-label': label }).props.onChange({ target: { value } }));
  await change('管理已有 Node', target.id); await click('编辑此 Node'); await change('编辑 Node 名称', 'pending save');
  await act(async () => { button('保存 Node 修改').props.onClick(); });
  await click('取消 Node 编辑');
  assert.equal(exactButton('删除 Node · ' + target.id).props.disabled, true);
  await act(async () => saveResolve(failure));
  assert.equal(exactButton('删除 Node · ' + target.id).props.disabled, false);
  await act(async () => exactButton('编辑 A · ' + survivor.id).props.onClick());
  await change('A quota bytes', '8123');
  await act(async () => exactButton('删除 Node · ' + target.id).props.onClick());
  assert.equal(button('测试 SSH（fresh）').props.disabled, true);
  await act(async () => { button('确认删除此 Node').props.onClick(); });
  await click('取消 Node 删除');
  assert.equal(exactButton('删除 Node · ' + target.id).props.disabled, true);
  assert.equal(button('编辑此 Node').props.disabled, true);
  await act(async () => deleteResolve(failure));
  assert.equal(exactButton('删除 Node · ' + target.id).props.disabled, false);
  assert.doesNotMatch(markup(), /original-409/);
  await act(async () => exactButton('删除 Node · ' + target.id).props.onClick());
  await act(async () => { button('确认删除此 Node').props.onClick(); });
  pageNodes = [survivor]; failList = true;
  await act(async () => deleteResolve({ ok: true, value: { id: target.id } }));
  assert.match(markup(), /Node 已删除|list failed after commit/);
  assert.equal(renderer.root.findByProps({ 'aria-label': 'A quota bytes' }).props.value, '8123');
  assert.equal(exactButton('删除 Node · ' + survivor.id).props.disabled, true);
  assert.deepEqual(pageCalls.filter(c => c[0] === 'delete'), [['delete', target.id], ['delete', target.id]]);
  console.log('Node DELETE REST/confirmation PASS: exact single target, cancel, failure recovery, unknown no replay, actual settle callbacks and late isolation; component fixtures only');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
