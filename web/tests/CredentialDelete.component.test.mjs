import assert from 'node:assert/strict';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';
import { fileURLToPath } from 'node:url';
const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
let renderer;
try {
  const { testCredentialDeleteREST } = await vite.ssrLoadModule('/src/api/credential-delete.test.ts'); await testCredentialDeleteREST(assert);
  const { CredentialDelete } = await vite.ssrLoadModule('/src/features/nodes/CredentialDelete.tsx');
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { MemoryRouter } = await import('react-router-dom');
  const time = '2026-10-11T00:00:00Z';
  const first = { id: 'c/one?#', name: 'safe one', type: 'password', updated_at: time };
  const second = { ...first, id: 'c/two', name: 'safe two', type: 'private_key' };
  let finish, failure, calls = 0, deleted = [], locks = [], unchecked = 0, cancelled = 0;
  const api = { kind: 'rest', deleteCredential: async () => { calls++; return failure ? { ok: false, error: failure } : new Promise(r => { finish = r; }); } };
  const tree = (credential = first, client = api) => React.createElement(ApiProvider, { client }, React.createElement(CredentialDelete, { credential, onDeleted: (id, visible) => deleted.push([id, visible]), onUnchecked: () => unchecked++, onCancel: () => cancelled++, onPendingChange: (id, pending) => locks.push([id, pending]) }));
  const button = label => renderer.root.findAllByType('button').find(b => b.children.includes(label));
  const control = label => renderer.root.findByProps({ 'aria-label': label });
  const click = async label => act(async () => { button(label).props.onClick(); });
  const change = async (label, value) => act(async () => { control(label).props.onChange({ target: { value } }); });
  const text = () => JSON.stringify(renderer.toJSON());
  await act(async () => { renderer = create(tree()); }); await click('取消凭据删除'); assert.equal(calls, 0);
  const nodeRef = { node_id: 'reference', alias: '引用节点', host: 'reference.example', ssh_port: 2222, removed: false };
  failure = { phase: 'fetch', cause: 'backend_error', code: 'CONFLICT', requestId: 'reference-refused',
    message: '此凭据仍有节点引用。', details: { reason: 'credential_in_use', nodes: [nodeRef] } };
  await click('确认删除此凭据');
  assert.match(text(), /凭据仍在使用/); assert.match(text(), /引用节点.*reference\.example.*2222/);
  assert.doesNotMatch(text(), /后端错误/);
  const diagnostics = renderer.root.findByType('details');
  assert.equal(diagnostics.props.open, undefined);
  assert.match(JSON.stringify(diagnostics.findByType('p').children), /CONFLICT.*reference-refused/);
  assert.equal(text().match(/reference-refused/g).length, 1);
  failure = { phase: 'fetch', cause: 'backend_error', code: 'INTERNAL_ERROR', requestId: 'original-failed', message: 'internal error' };
  await click('确认删除此凭据'); assert.match(text(), /safe one/); assert.match(text(), /original-failed/); assert.equal(button('确认删除此凭据').props.disabled, false);
  failure = { phase: 'network', cause: 'unreachable', message: 'lost' }; await click('确认删除此凭据'); const n = calls;
  assert.equal(unchecked, 1); assert.match(text(), /可能已删除/); await click('确认删除此凭据'); assert.equal(calls, n);
  for (const event of ['cancel', 'target', 'reread', 'api', 'aba', 'unmount']) {
    await act(async () => renderer.unmount()); failure = null;
    await act(async () => { renderer = create(tree()); });
    await click('确认删除此凭据'); const before = calls; await click('确认删除此凭据'); assert.equal(calls, before);
    assert.deepEqual(locks.at(-1), [first.id, true]);
    if (event === 'cancel') {
      assert.equal(button('取消凭据删除').props.disabled, true);
      await click('返回凭据清单');
    }
    if (event === 'target') await act(async () => renderer.update(tree(second)));
    if (event === 'reread') await act(async () => renderer.update(tree({ ...first })));
    if (event === 'api' || event === 'aba') await act(async () => renderer.update(tree(first, { ...api })));
    if (event === 'aba') await act(async () => renderer.update(tree()));
    if (event === 'unmount') await act(async () => renderer.unmount());
    assert.deepEqual(locks.at(-1), [first.id, true]);
    await act(async () => finish({ ok: true, value: { id: first.id } }));
    assert.deepEqual(deleted.at(-1), [first.id, false]); assert.deepEqual(locks.at(-1), [first.id, false]);
  }
  await act(async () => renderer.unmount());
  let credentials = [first, second], finishDelete, finishRead, delayRead = false, failRead = false, mutations = [], finishSave;
  const node = { id: 'node', alias: 'node', host: 'saved', sshPort: 22, credentialId: second.id, createdAt: time, updatedAt: time };
  const client = { kind: 'rest',
    getPasswordPolicy: async () => ({ ok: true, value: { workspace: true, original: null, latest: null, can_continue: false } }),
    getCoreVersions: async () => ({ ok: false, error: { phase: 'fetch', cause: 'backend_error', message: 'catalog unavailable' } }),
    exportNodeDraft: async id => ({ ok: true, value: { filename: 'xui-node-draft.json', blob: new Blob([JSON.stringify({
      node_id: id, draft_version: 2, document: { schema_version: 'xui-draft/v1', core: { core_type: 'xray', target_version: '26.7.28', api_address: '127.0.0.1:19085' } },
    })], { type: 'application/json' }) } }), listNodes: async () => ({ ok: true, value: [node] }), listCredentials: async () => delayRead ? new Promise(r => { finishRead = r; }) : failRead ? { ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'UNAVAILABLE', message: 'read failed' } } : { ok: true, value: [...credentials] }, deleteCredential: async id => { mutations.push(['DELETE', id]); return new Promise(r => { finishDelete = v => { if (v.ok) credentials = credentials.filter(c => c.id !== id); r(v); }; }); }, getNodeQuota: async () => ({ ok: false, error: { code: 'NOT_FOUND', message: 'missing' } }), updateNode: async (id, patch) => { mutations.push(['PATCH', id, patch]); return new Promise(r => { finishSave = r; }); } };
  const openClone = async () => {
    await click('克隆节点');
    await change('克隆来源节点', node.id);
  };
  const page = c => React.createElement(ApiProvider, { client: c }, React.createElement(MemoryRouter, null, React.createElement(NodesPage)));
  const openRegistration = async () => { await click('接入节点'); await click('仅登记连接资料（不安装）'); };
  await act(async () => { renderer = create(page(client)); });
  await openRegistration();
  await change('SSH 凭据', first.id); await change('节点名称', 'create-preserved'); await change('SSH 地址', 'create-host');
  await openClone(); await change('新节点名称', 'clone-preserved'); await change('新节点主机地址', 'clone-host'); await change('新节点内核 API 地址', 'api'); await change('新节点凭据', first.id);
  await change('选择管理节点', node.id); await click('编辑此节点'); await change('编辑节点名称', 'edit-preserved'); await change('编辑 SSH 凭据', first.id);
  await click('删除此凭据'); assert.equal(button('保存节点修改').props.disabled, true); assert.equal(button('创建节点').props.disabled, true); assert.equal(button('核对新节点').props.disabled, true); assert.equal(button('编辑此凭据').props.disabled, true);
  await click('确认删除此凭据'); await click('返回凭据清单'); assert.equal(button('删除此凭据').props.disabled, true); assert.equal(button('保存节点修改').props.disabled, true);
  await click('重读凭据列表'); assert.equal(button('删除此凭据').props.disabled, true);
  await act(async () => finishDelete({ ok: true, value: { id: first.id } }));
  assert.equal(control('SSH 凭据').props.value, ''); assert.equal(control('新节点凭据').props.value, ''); assert.equal(control('编辑 SSH 凭据').props.value, '');
  assert.equal(control('节点名称').props.value, 'create-preserved'); assert.equal(control('新节点名称').props.value, 'clone-preserved'); assert.equal(control('编辑节点名称').props.value, 'edit-preserved');
  for (const label of ['SSH 凭据', '新节点凭据', '编辑 SSH 凭据']) assert(!control(label).findAllByType('option').some(o => o.props.value === first.id));
  await change('SSH 凭据', second.id); await change('编辑 SSH 凭据', second.id); await click('保存节点修改'); await click('取消节点编辑'); assert.equal(button('删除此凭据').props.disabled, true);
  await act(async () => finishSave({ ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'INTERNAL_ERROR', message: 'failed' } }));
  assert.equal(button('删除此凭据').props.disabled, false);
  await click('删除此凭据'); await click('确认删除此凭据');
  failRead = true;
  await act(async () => finishDelete({ ok: true, value: { id: second.id } }));
  assert.match(text(), /凭据已删除/); assert.match(text(), /凭据列表重读失败/); assert.equal(button('创建节点').props.disabled, true); assert.equal(button('核对新节点').props.disabled, true);
  failRead = false; delayRead = true; await click('重读凭据列表'); assert.equal(control('新节点凭据').props.disabled, true); assert.equal(button('创建节点').props.disabled, true);
  delayRead = false;
  const oldRead = finishRead;
  await act(async () => renderer.update(page({ ...client, listCredentials: async () => ({ ok: false, error: { phase: 'fetch', cause: 'backend_error', message: 'new source failed' } }) })));
  await act(async () => oldRead({ ok: true, value: [first] })); assert.doesNotMatch(text(), /safe one/);
  await act(async () => renderer.unmount()); credentials = [first, second];
  const abaClient = { ...client, listCredentials: async () => ({ ok: true, value: [...credentials] }) };
  await act(async () => { renderer = create(page(abaClient)); });
  await openRegistration();
  await change('SSH 凭据', first.id); await click('删除此凭据'); await click('确认删除此凭据');
  await act(async () => renderer.update(page({ ...abaClient })));
  await act(async () => renderer.update(page(abaClient)));
  await openRegistration();
  await change('SSH 凭据', first.id); assert.equal(button('删除此凭据').props.disabled, true);
  await act(async () => finishDelete({ ok: true, value: { id: first.id } }));
  assert(!control('SSH 凭据').findAllByType('option').some(o => o.props.value === first.id));
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '确认删除凭据' }).length, 0);
  await act(async () => renderer.unmount()); credentials = [first, second];
  const relatedSaves = { ...client,
    cloneNode: async () => new Promise(resolve => { finishSave = resolve; }),
    createNode: async () => new Promise(resolve => { finishSave = resolve; }),
    updateCredential: async () => new Promise(resolve => { finishSave = resolve; }),
  };
  for (const kind of ['clone', 'create', 'credential']) {
    await act(async () => { renderer = create(page(relatedSaves)); });
    await openRegistration();
    await change('SSH 凭据', first.id);
    if (kind === 'clone') {
      await openClone(); await change('新节点名称', 'new'); await change('新节点主机地址', 'new-host'); await change('新节点内核 API 地址', 'api'); await change('新节点凭据', first.id);
      await click('核对新节点'); await click('确认创建新节点'); await act(async () => renderer.root.findByProps({ 'aria-labelledby': 'clone-node-heading' }).findAllByType('button').find(b => b.children.includes('取消')).props.onClick());
    } else if (kind === 'create') {
      await change('节点名称', 'new'); await change('SSH 地址', 'new-host'); await click('创建节点');
    } else {
      await click('编辑此凭据'); await change('编辑凭据名称', 'new'); await click('保存凭据修改'); await click('返回凭据清单');
    }
    assert.equal(button('删除此凭据').props.disabled, true, kind + ' retains lock');
    await click('重读凭据列表'); assert.equal(button('删除此凭据').props.disabled, true);
    await act(async () => finishSave({ ok: false, error: { phase: 'fetch', cause: 'backend_error', code: 'INTERNAL_ERROR', message: 'failed' } }));
    assert.equal(button('删除此凭据').props.disabled, false, kind + ' settled');
    await act(async () => renderer.unmount());
  }
  credentials = [first, second];
  const clonePageClient = { ...client, cloneNode: async () => ({ ok: true, value: { node: { ID: 'page-saved-clone', Alias: 'survivor-clone', Host: 'survivor-host', SSHPort: 22 }, draft: { draft_version: 2 }, source: { node_id: node.id, draft_version: 1, saved_at: time }, node_policy: null } }) };
  await act(async () => { renderer = create(page(clonePageClient)); });
  await openRegistration();
  await openClone(); await change('新节点名称', 'survivor-clone'); await change('新节点主机地址', 'survivor-host'); await change('新节点内核 API 地址', 'api'); await change('新节点凭据', second.id);
  await click('核对新节点'); assert.equal(button('确认创建新节点').props.disabled, false);
  await change('SSH 凭据', first.id); await click('删除此凭据'); await click('确认删除此凭据');
  await act(async () => finishDelete({ ok: true, value: { id: first.id } }));
  assert.equal(button('确认创建新节点').props.disabled, false); assert.equal(control('新节点凭据').props.value, second.id); assert.equal(control('新节点名称').props.value, 'survivor-clone');
  await click('确认创建新节点'); assert.match(text(), /page-saved-clone/);
  await click('重读凭据列表'); assert.match(text(), /page-saved-clone/); assert.match(text(), /survivor-clone/);
  await change('SSH 凭据', second.id); await click('删除此凭据'); await click('确认删除此凭据');
  await act(async () => finishDelete({ ok: true, value: { id: second.id } }));
  assert.doesNotMatch(text(), /page-saved-clone/); assert.equal(control('新节点凭据').props.value, ''); assert.equal(button('核对新节点').props.disabled, true);
  console.log('Credential DELETE exact wire, final confirmation, real settlement lock, unknown/late isolation and three consumer refresh checks passed');
} finally { if (renderer) await act(async () => renderer.unmount()); await vite.close(); }
