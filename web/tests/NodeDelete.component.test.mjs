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
  const cancelDialog = id => act(async () => renderer.root.findByProps({ 'aria-labelledby': id })
    .findAllByType('button').find(b => b.children.includes('取消')).props.onClick());
  const click = async text => act(async () => { await button(text).props.onClick(); });
  await act(async () => { renderer = create(tree()); });
  for (const expected of ['exact/Node %2F', 'chosen Node', '127.0.0.1', '9']) assert.ok(markup().includes(expected));
  await cancelDialog('remove-node-title'); assert.equal(calls.length, 0);
  await click('确认移除'); assert.deepEqual(calls, [node.id]);
  assert.match(markup(), /original-409|CONFLICT/);
  assert.ok(button('确认移除')); mode = 'success'; await click('确认移除');
  assert.equal(calls.length, 2); assert.ok(events.some(e => e[0] === 'deleted'));
  await act(async () => renderer.unmount()); await act(async () => { renderer = create(tree()); });
  mode = 'unknown'; await click('确认移除'); const count = calls.length;
  assert.equal(button('确认移除').props.disabled, true);
  await click('确认移除'); assert.equal(calls.length, count);
  await click('重读节点列表核清结果'); assert.equal(calls.length, count);
  for (const invalidate of ['cancel', 'refresh', 'target', 'api', 'unmount']) {
    await act(async () => renderer.unmount()); await act(async () => { renderer = create(tree()); });
    mode = 'pending'; const start = calls.length;
    await act(async () => { button('确认移除').props.onClick(); button('确认移除').props.onClick(); });
    assert.equal(calls.length, start + 1);
    const previous = events.length;
    if (invalidate === 'cancel') await cancelDialog('remove-node-title');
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
  const before = calls.length; await click('确认移除'); assert.equal(calls.length, before);
  await act(async () => renderer.unmount());
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const time = '2026-10-11T00:00:00Z';
  const target = { ...node, credentialId: 'credential', createdAt: time, updatedAt: time };
  const survivor = { ...target, id: 'survivor', alias: 'keep' };
  let pageNodes = [target, survivor], deleteResolve, saveResolve, failList = false;
  const pageCalls = [];
  const pageApi = { kind: 'rest',
    getPasswordPolicy: async () => ({ ok: true, value: { workspace: true, original: null, latest: null, can_continue: false } }),
    exportNodeDraft: async id => ({ ok: true, value: { filename: 'xui-node-draft.json', blob: new Blob([JSON.stringify({
      node_id: id, draft_version: 2, document: { core: { core_type: 'xray', target_version: '26.7.28', api_address: '127.0.0.1:19085' } },
    })]) } }),
    getCoreVersions: async () => failure,
    listNodes: async () => failList ? { ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'UNAVAILABLE', message: 'list failed after commit' } } : { ok: true, value: [...pageNodes] },
    listCredentials: async () => ({ ok: true, value: [{ id: 'credential', name: 'safe', type: 'password', updated_at: time }] }),
    updateNode: async id => { pageCalls.push(['save', id]); return new Promise(resolve => { saveResolve = resolve; }); },
    deleteNode: async id => { pageCalls.push(['delete', id]); return new Promise(resolve => { deleteResolve = resolve; }); },
    getNodeQuota: async id => { pageCalls.push(['quota', id]); return { ok: true, value: { node_id: id, quota_bytes: 7, node_usage_mode: 'sum_in_out' } }; },
    getNodeTraffic: async id => ({ ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'UNAVAILABLE', message: 'fixture traffic' } }),
  };
  await act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: pageApi }, React.createElement(NodesPage)))); });
  const rowButton = (id, text) => renderer.root.findAllByType('tr')
    .find(row => row.findAllByProps({ id: 'fleet-' + id }).length)
    .findAllByType('button').find(b => b.children.join('') === text);
  const change = async (label, value) => act(async () => renderer.root.findByProps({ 'aria-label': label }).props.onChange({ target: { value } }));
  await change('选择管理节点', target.id); await click('编辑此节点'); await change('编辑节点名称', 'pending save');
  await act(async () => { button('保存节点修改').props.onClick(); });
  await click('取消节点编辑');
  assert.equal(rowButton(target.id, '移除登记').props.disabled, true);
  await act(async () => saveResolve(failure));
  assert.equal(rowButton(target.id, '移除登记').props.disabled, false);
  await act(async () => rowButton(survivor.id, '设置节点额度').props.onClick());
  await change('节点额度 A（字节）', '8123');
  await act(async () => rowButton(target.id, '移除登记').props.onClick());
  assert.equal(button('测试 SSH 连接').props.disabled, true);
  await act(async () => { button('确认移除').props.onClick(); });
  await cancelDialog('remove-node-title');
  assert.equal(rowButton(target.id, '移除登记').props.disabled, true);
  assert.equal(button('编辑此节点').props.disabled, true);
  await act(async () => deleteResolve(failure));
  assert.equal(rowButton(target.id, '移除登记').props.disabled, false);
  assert.doesNotMatch(markup(), /original-409/);
  await act(async () => rowButton(target.id, '移除登记').props.onClick());
  await act(async () => { button('确认移除').props.onClick(); });
  pageNodes = [survivor]; failList = true;
  await act(async () => deleteResolve({ ok: true, value: { id: target.id } }));
  assert.match(markup(), /节点 已删除|list failed after commit/);
  assert.equal(renderer.root.findByProps({ 'aria-label': '节点额度 A（字节）' }).props.value, '8123');
  assert.equal(rowButton(survivor.id, '移除登记').props.disabled, true);
  assert.deepEqual(pageCalls.filter(c => c[0] === 'delete'), [['delete', target.id], ['delete', target.id]]);
  await act(async () => renderer.unmount());
  pageNodes = [target, survivor]; failList = false;
  pageApi.resetNodeTraffic = async id => ({ ok: true, value: { id: 'original-reset-task', kind: 'node.traffic.reset', node_id: id, status: 'queued', phase: 'queued', progress: 0, created_at: time, updated_at: time, payload: { node_id: id, outcome: 'queued', received: null } } });
  pageApi.getTaskRecord = async id => ({ ok: true, value: { id, kind: 'node.traffic.reset', node_id: target.id, status: 'running', phase: 'independent-read', progress: 1, created_at: time, updated_at: time, payload: { node_id: target.id, outcome: 'queued', received: null } } });
  await act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: pageApi }, React.createElement(NodesPage)))); });
  await act(async () => rowButton(target.id, '设置节点额度').props.onClick());
  await click('重置此节点额度 A 本周期');
  assert.match(markup(), /original-reset-task/);
  pageNodes = [survivor];
  await click('刷新节点列表');
  assert.match(markup(), /original-reset-task/, 'an absent selected Node must preserve the accepted original Task subtree');
  assert.equal(button('重置此节点额度 A 本周期').props.disabled, true);
  await click('读取重置任务'); assert.match(markup(), /independent-read/);
  for (const outcome of ['success', 'unknown']) {
    await act(async () => renderer.unmount());
    pageNodes = [target, survivor]; let oldDelete;
    pageApi.deleteNode = async () => new Promise(resolve => { oldDelete = resolve; });
    const pageTree = client => React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client }, React.createElement(NodesPage)));
    await act(async () => { renderer = create(pageTree(pageApi)); });
    await act(async () => rowButton(target.id, '移除登记').props.onClick());
    await act(async () => { void button('确认移除').props.onClick(); });
    const otherApi = { ...pageApi, listNodes: async () => ({ ok: true, value: [survivor] }) };
    await act(async () => renderer.update(pageTree(otherApi)));
    await act(async () => renderer.update(pageTree(pageApi)));
    await click('克隆节点'); await change('克隆来源节点', survivor.id);
    await change('新节点名称', 'new-source-input');
    let listReads = 0;
    const originalList = pageApi.listNodes;
    pageApi.listNodes = async () => { listReads++; return originalList(); };
    await act(async () => oldDelete(outcome === 'success' ? { ok: true, value: { id: target.id } } : { ok: false, error: { phase: 'network', cause: 'unreachable', message: 'old-source-unknown' } }));
    assert.equal(listReads, 0, 'a late old generation must not initiate a refresh in the new source');
    assert.equal(rowButton(target.id, '移除登记').props.disabled, true, 'a current list read before actual delete settlement needs an explicit reread');
    assert.equal(renderer.root.findByProps({ 'aria-label': '新节点名称' }).props.value, 'new-source-input');
    assert.doesNotMatch(markup(), /节点 已删除|old-source-unknown/);
    if (outcome === 'success') pageNodes = [survivor];
    await click('刷新节点列表');
    assert.equal(listReads, 1);
    assert.equal(rowButton(survivor.id, '移除登记').props.disabled, false);
    pageApi.listNodes = originalList;
  }
  for (const cause of ['unreachable', 'invalid_response']) {
    await act(async () => renderer.unmount());
    pageNodes = [target, survivor]; let unknownDelete;
    pageApi.deleteNode = async id => { pageCalls.push(['unknown-delete', id]); return new Promise(resolve => { unknownDelete = resolve; }); };
    await act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: pageApi }, React.createElement(NodesPage)))); });
    await act(async () => rowButton(target.id, '移除登记').props.onClick());
    await act(async () => { void button('确认移除').props.onClick(); });
    await click('刷新节点列表');
    assert.equal(rowButton(target.id, '移除登记').props.disabled, true, 'a successful reread cannot release a still in-flight delete');
    const count = pageCalls.filter(c => c[0] === 'unknown-delete').length;
    await act(async () => unknownDelete({ ok: false, error: { phase: 'fetch', cause, message: 'unknown-after-refresh' } }));
    assert.equal(rowButton(target.id, '移除登记').props.disabled, true, 'a list read before actual unknown settlement is not a safe current candidate');
    assert.match(markup(), /需核清/);
    assert.equal(pageCalls.filter(c => c[0] === 'unknown-delete').length, count);
    await click('刷新节点列表');
    assert.equal(rowButton(survivor.id, '移除登记').props.disabled, false);
    assert.equal(pageCalls.filter(c => c[0] === 'unknown-delete').length, count, 'explicit recovery is GET only');
  }
  const matrix = [
    { name: 'NodeEdit Save', method: 'updateNode', prepare: async () => { await change('选择管理节点', target.id); await click('编辑此节点'); await change('编辑节点名称', 'matrix-save'); }, start: '保存节点修改', hide: async () => click('取消节点编辑') },
    { name: 'SSHTest', method: 'testNodeSSH', prepare: async () => change('选择管理节点', target.id), start: '测试 SSH 连接', hide: async () => change('选择管理节点', survivor.id) },
    { name: 'HostKey confirm', method: 'confirmHostKey', prepare: async () => { await change('选择管理节点', target.id); await click('测试 SSH 连接'); }, start: '确认此主机密钥', hide: async () => click('取消确认') },
    { name: 'Bootstrap', method: 'bootstrapNode', prepare: async () => { await change('选择管理节点', target.id); await click('测试 SSH 连接'); await change('节点组件版本', 'v0.1.3'); await change('内核类型', 'xray'); await change('内核版本', '26.7.28'); await change('内核 API 地址', 'matrix-bootstrap'); }, start: '开始初始化', hide: async () => click('刷新节点列表') },
    { name: 'Clone quota', method: 'getNodeQuota', prepare: async () => { await click('克隆节点'); await change('克隆来源节点', target.id); await change('新节点名称', 'matrix-clone'); await change('新节点主机地址', '127.0.0.1'); await change('新节点凭据', 'credential'); await change('新节点内核 API 地址', 'matrix-api'); }, start: '核对新节点', hide: async () => cancelDialog('clone-node-heading') },
    { name: 'Clone save', method: 'cloneNode', prepare: async () => { await click('克隆节点'); await change('克隆来源节点', target.id); await change('新节点名称', 'matrix-clone'); await change('新节点主机地址', '127.0.0.1'); await change('新节点凭据', 'credential'); await change('新节点内核 API 地址', 'matrix-api'); await click('核对新节点'); }, start: '确认创建新节点', hide: async () => change('克隆来源节点', survivor.id) },
    { name: 'A read', method: 'getNodeQuota', prepare: async () => { await act(async () => rowButton(target.id, '设置节点额度').props.onClick()); }, start: '重新读取中心 A', hide: async () => { await act(async () => rowButton(survivor.id, '设置节点额度').props.onClick()); } },
    { name: 'A save', method: 'patchNodeQuota', prepare: async () => { await act(async () => rowButton(target.id, '设置节点额度').props.onClick()); await change('节点额度 A（字节）', '431'); }, start: async () => { void renderer.root.findByProps({ 'aria-label': '保存节点额度 A' }).props.onSubmit({ preventDefault() {} }); }, hide: async () => { await act(async () => rowButton(survivor.id, '设置节点额度').props.onClick()); } },
    { name: 'traffic read', method: 'getNodeTraffic', prepare: async () => { await act(async () => rowButton(target.id, '设置节点额度').props.onClick()); }, start: '读取节点用量', hide: async () => click('刷新节点列表') },
    { name: 'traffic reset', method: 'resetNodeTraffic', prepare: async () => { await act(async () => rowButton(target.id, '设置节点额度').props.onClick()); }, start: '重置此节点额度 A 本周期', hide: async () => { await act(async () => rowButton(survivor.id, '设置节点额度').props.onClick()); } },
  ];
  for (const scenario of matrix) {
    await act(async () => renderer.unmount());
    let pendingConsumer, deferConsumer = false, consumerCalls = 0, deletes = 0;
    const challenge = { type: 'ssh_trust_confirmation_required', node_id: target.id, trusted: { endpoint: null, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:old', version: '5', confirmed: false }, observed: { endpoint: target.host + ':' + target.sshPort, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:new' } };
    const api = { ...pageApi, listNodes: async () => ({ ok: true, value: [target, survivor] }),
      deleteNode: async () => { deletes++; return failure; },
      getNodeQuota: async id => ({ ok: true, value: { node_id: id, quota_bytes: 7, node_usage_mode: 'sum_in_out' } }),
      getNodeTraffic: async () => failure,
      updateNode: async () => failure, cloneNode: async () => failure, patchNodeQuota: async () => failure, resetNodeTraffic: async () => failure,
      testNodeSSH: async () => scenario.method === 'confirmHostKey' ? { ...failure, error: { ...failure.error, details: challenge } } : { ok: true, value: { auth: true, command: true } },
      confirmHostKey: async () => failure, bootstrapNode: async () => failure,
    };
    const originalConsumer = api[scenario.method];
    api[scenario.method] = async (...args) => { consumerCalls++; if (deferConsumer) { deferConsumer = false; return new Promise(resolve => { pendingConsumer = resolve; }); } return originalConsumer(...args); };
    const pageTree = client => React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client }, React.createElement(NodesPage)));
    await act(async () => { renderer = create(pageTree(api)); });
    await scenario.prepare(); deferConsumer = true; const before = consumerCalls;
    await act(async () => { if (typeof scenario.start === 'function') await scenario.start(); else void button(scenario.start).props.onClick(); });
    assert.equal(consumerCalls, before + 1, scenario.name + ' really starts');
    assert.equal(rowButton(target.id, '移除登记').props.disabled, true, scenario.name + ' blocks same target delete');
    assert.equal(rowButton(survivor.id, '移除登记').props.disabled, false, scenario.name + ' allows independent target');
    await scenario.hide();
    assert.equal(rowButton(target.id, '移除登记').props.disabled, true, scenario.name + ' stays locked after local hide/target/refresh');
    await act(async () => rowButton(target.id, '移除登记').props.onClick()); assert.equal(deletes, 0);
    const other = { ...api, listNodes: async () => ({ ok: true, value: [target, survivor] }) };
    await act(async () => renderer.update(pageTree(other)));
    assert.equal(rowButton(target.id, '移除登记').props.disabled, false, scenario.name + ' lock is source-specific');
    await act(async () => renderer.update(pageTree(api)));
    assert.equal(rowButton(target.id, '移除登记').props.disabled, true, scenario.name + ' survives API A-B-A');
    await act(async () => pendingConsumer({ ok: false, error: { ...failure.error, requestId: 'late-consumer-only' } }));
    assert.equal(rowButton(target.id, '移除登记').props.disabled, false, scenario.name + ' releases only at real settle');
    assert.doesNotMatch(markup(), /late-consumer-only/, scenario.name + ' old UI result stays isolated');
    console.log('actual-settle consumer PASS: ' + scenario.name);
  }
  for (const scenario of matrix) {
    await act(async () => renderer.unmount());
    let pendingDelete, consumerCalls = 0, deletionCalls = 0;
    const challenge = { type: 'ssh_trust_confirmation_required', node_id: target.id, trusted: { endpoint: null, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:old', version: '5', confirmed: false }, observed: { endpoint: target.host + ':' + target.sshPort, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:new' } };
    const api = { ...pageApi, listNodes: async () => ({ ok: true, value: [target, survivor] }),
      deleteNode: async () => { deletionCalls++; return new Promise(resolve => { pendingDelete = resolve; }); },
      getNodeQuota: async id => ({ ok: true, value: { node_id: id, quota_bytes: 7, node_usage_mode: 'sum_in_out' } }),
      getNodeTraffic: async () => failure, updateNode: async () => failure, cloneNode: async () => failure, patchNodeQuota: async () => failure, resetNodeTraffic: async () => failure,
      testNodeSSH: async () => scenario.method === 'confirmHostKey' ? { ...failure, error: { ...failure.error, details: challenge } } : { ok: true, value: { auth: true, command: true } }, confirmHostKey: async () => failure, bootstrapNode: async () => failure,
    };
    const originalConsumer = api[scenario.method];
    api[scenario.method] = async (...args) => { consumerCalls++; return originalConsumer(...args); };
    await act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: api }, React.createElement(NodesPage)))); });
    await scenario.prepare(); let before = consumerCalls;
    await act(async () => rowButton(target.id, '移除登记').props.onClick());
    await act(async () => { void button('确认移除').props.onClick(); });
    const tryBlocked = async () => {
      if (typeof scenario.start === 'function') await act(scenario.start);
      else { assert.equal(button(scenario.start).props.disabled, true, scenario.name + ' disabled while delete is in flight'); await act(async () => { await button(scenario.start).props.onClick(); }); }
      assert.equal(consumerCalls, before, scenario.name + ' does not reach API while delete is in flight');
    };
    await tryBlocked(); await cancelDialog('remove-node-title'); await tryBlocked();
    await click('刷新节点列表');
    if (scenario.method === 'getNodeQuota') {
      // A list refresh reads each confirmed row independently of the blocked editor/clone action.
      assert.equal(consumerCalls, before + 2);
      before = consumerCalls;
    }
    await tryBlocked();
    assert.equal(deletionCalls, 1, 'cancel/refresh does not replay DELETE');
    await act(async () => pendingDelete(failure));
    if (typeof scenario.start !== 'function') assert.equal(button(scenario.start).props.disabled, false, scenario.name + ' restored after definite failure settles');
    await act(async () => { if (typeof scenario.start === 'function') await scenario.start(); else await button(scenario.start).props.onClick(); });
    assert.equal(consumerCalls, before + 1, scenario.name + ' explicit recovery only after actual settlement');
    console.log('delete-to-consumer PASS: ' + scenario.name);
  }
  for (const outcome of ['confirmation', 'receipt', 'error']) {
    await act(async () => renderer.unmount());
    let nodes = [target, survivor]; let deleteOther;
    const saved = { node: { ID: 'surviving-clone-receipt', Alias: 'surviving-clone-input', Host: '127.0.0.1', SSHPort: 22 }, draft: { draft_version: 2 }, source: { node_id: survivor.id, draft_version: 1, saved_at: time }, node_policy: null };
    const api = { ...pageApi, listNodes: async () => ({ ok: true, value: [...nodes] }),
      getNodeQuota: async id => ({ ok: true, value: { node_id: id, quota_bytes: 7, node_usage_mode: 'sum_in_out' } }),
      cloneNode: async () => outcome === 'receipt' ? { ok: true, value: saved } : { ...failure, error: { ...failure.error, requestId: 'surviving-clone-error' } },
      deleteNode: async () => new Promise(resolve => { deleteOther = resolve; }),
    };
    await act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: api }, React.createElement(NodesPage)))); });
    await click('克隆节点'); await change('克隆来源节点', survivor.id); await change('新节点名称', 'surviving-clone-input'); await change('新节点主机地址', '127.0.0.1'); await change('新节点凭据', 'credential'); await change('新节点内核 API 地址', 'surviving-clone-api');
    await click('核对新节点'); if (outcome !== 'confirmation') await click('确认创建新节点');
    const cloneBefore = renderer.root.findByProps({ 'aria-label': '克隆新节点' });
    await act(async () => rowButton(target.id, '移除登记').props.onClick());
    await act(async () => { void button('确认移除').props.onClick(); });
    nodes = [survivor]; await act(async () => deleteOther({ ok: true, value: { id: target.id } }));
    assert.equal(renderer.root.findByProps({ 'aria-label': '克隆新节点' }), cloneBefore, 'same API survivor Clone stays mounted');
    if (outcome === 'receipt') assert.match(markup(), /surviving-clone-input/);
    else assert.equal(renderer.root.findByProps({ 'aria-label': '新节点名称' }).props.value, 'surviving-clone-input');
    if (outcome === 'confirmation') assert.equal(button('确认创建新节点').props.disabled, false);
    else assert.match(markup(), outcome === 'receipt' ? /surviving-clone-receipt/ : /surviving-clone-error/);
    console.log('survivor Clone PASS: ' + outcome);
  }
  await act(async () => renderer.unmount());
  let taskRead, taskReads = 0;
  const accepted = { id: 'bootstrap-original', kind: 'node.bootstrap', node_id: target.id, status: 'queued', phase: 'queued', progress: 0, created_at: time, updated_at: time, payload: {} };
  const taskApi = { ...pageApi, listNodes: async () => ({ ok: true, value: [target, survivor] }),
    testNodeSSH: async () => ({ ok: true, value: { auth: true, command: true } }), bootstrapNode: async () => ({ ok: true, value: accepted }),
    getTaskRecord: async () => { taskReads++; return new Promise(resolve => { taskRead = resolve; }); },
  };
  const taskTree = client => React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client }, React.createElement(NodesPage)));
  await act(async () => { renderer = create(taskTree(taskApi)); });
  await change('选择管理节点', target.id); await click('测试 SSH 连接'); await change('节点组件版本', 'v0.1.3'); await change('内核类型', 'xray'); await change('内核版本', '26.7.28'); await change('内核 API 地址', 'task-api'); await click('开始初始化');
  await act(async () => { void button('读取本次任务').props.onClick(); }); const oldTaskRead = taskRead;
  const nextTaskApi = { ...taskApi, getTaskRecord: async () => ({ ok: true, value: { ...accepted, phase: 'current-task-source' } }) };
  await act(async () => renderer.update(taskTree(nextTaskApi)));
  await click('读取本次任务');
  await act(async () => oldTaskRead({ ok: true, value: { ...accepted, phase: 'late-old-task-source' } }));
  assert.match(markup(), /current-task-source/); assert.doesNotMatch(markup(), /late-old-task-source/);
  await change('选择管理节点', survivor.id); assert.match(markup(), /bootstrap-original/);
  nextTaskApi.getTaskRecord = async () => ({ ok: true, value: { ...accepted, id: 'wrong-task-same-node' } });
  await click('读取本次任务'); assert.match(markup(), /任务目标不匹配/); assert.match(markup(), /bootstrap-original/); assert.doesNotMatch(markup(), /wrong-task-same-node/);
  assert.equal(taskReads, 1);
  console.log('Node DELETE REST/confirmation PASS: exact single target, cancel, failure recovery, unknown no replay, actual settle callbacks and late isolation; component fixtures only');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
