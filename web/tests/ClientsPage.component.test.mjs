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
  let failPatch = false, deferPatch = false, finishPatch;
  const bindingPatches = [];
  let trafficReads = 0, failTraffic = false;
  let listReads = 0, failList = false, deferList = false, deferCreate = false, deferPolicy = false;
  let finishList, finishCreate, finishPolicy;
  const identityReads = [], policyReads = [];
  let failUpdate = false, deferUpdate = false, failIdentity = false, finishUpdate;
  const identityUpdates = [];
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
      if (options.method === 'GET') {
        assert.deepEqual(options, { method: 'GET' });
        listReads++;
        if (failList) return failure('UNAVAILABLE', 503);
        const saved = [...identities.values()].sort((a, b) => a.id.localeCompare(b.id));
        if (deferList) { deferList = false; return new Promise((resolve) => { finishList = () => resolve(response(saved)); }); }
        return response(saved);
      }
      assert.equal(options.method, 'POST');
      const input = JSON.parse(options.body);
      if (failCreate) return failure('INTERNAL_ERROR', 500);
      if (identities.has(input.id)) return failure('CONFLICT', 409);
      const saved = { ...input, created_at: timestamp, updated_at: timestamp };
      identities.set(input.id, saved);
      if (deferCreate) { deferCreate = false; return new Promise((resolve) => { finishCreate = () => resolve(response(saved)); }); }
      return response(saved);
    }
    const patchBinding = path.match(/^\/api\/v1\/nodes\/(.+)\/clients\/(.+)$/);
    if (patchBinding) {
      assert.equal(options.method, 'PATCH');
      const key = JSON.stringify([decodeURIComponent(patchBinding[1]), decodeURIComponent(patchBinding[2])]);
      const patch = JSON.parse(options.body);
      bindingPatches.push({ key, patch });
      if (failPatch) return failure('INTERNAL_ERROR', 500);
      const saved = { ...bindings.get(key), ...patch, updated_at: '2026-11-01T02:03:04Z' };
      bindings.set(key, saved);
      if (deferPatch) { deferPatch = false; return new Promise(resolve => { finishPatch = () => resolve(response(saved)); }); }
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
    const policy = path.match(/^\/api\/v1\/clients\/(.+)\/traffic-policy$/);
    if (policy) {
      assert.deepEqual(options, { method: 'GET' });
      const clientId = decodeURIComponent(policy[1]);
      policyReads.push(clientId);
      const saved = { client_id: clientId, quota_bytes: clientId === 'zulu' ? 222 : 111, enabled: true, expires_at: null, reset_policy: null };
      if (deferPolicy) { deferPolicy = false; return new Promise((resolve) => { finishPolicy = () => resolve(response(saved)); }); }
      return response(saved);
    }
    const traffic = path.match(/^\/api\/v1\/clients\/(.+)\/traffic$/);
    if (traffic) {
      assert.deepEqual(options, { method: 'GET' });
      trafficReads++;
      if (failTraffic) return failure('UNAVAILABLE', 503);
      return response({ client_id: decodeURIComponent(traffic[1]), usage: null, watermarks: [] });
    }
    const identity = path.match(/^\/api\/v1\/clients\/(.+)$/);
    assert.ok(identity, `unexpected endpoint ${path}`);
    if (options.method === 'PATCH') {
      const clientId = decodeURIComponent(identity[1]);
      const patch = JSON.parse(options.body);
      identityUpdates.push({ clientId, patch });
      assert.deepEqual(Object.keys(patch), ['name', 'email', 'vless_uuid', 'hy2_auth']);
      if (failUpdate) return failure('CONFLICT', 409);
      const saved = { ...identities.get(clientId), ...patch, updated_at: '2026-10-04T02:03:04.123456789Z' };
      identities.set(clientId, saved);
      const value = { client: saved, affected_node_ids: [...bindings.values()].filter((b) => b.client_id === clientId).map((b) => b.node_id).sort() };
      if (deferUpdate) { deferUpdate = false; return new Promise((resolve) => { finishUpdate = () => resolve(response(value)); }); }
      return response(value);
    }
    assert.deepEqual(options, { method: 'GET' });
    if (failIdentity) return failure('UNAVAILABLE', 503);
    identityReads.push(decodeURIComponent(identity[1]));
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
  const select = async (id) => { await act(async () => { renderer.root.findByProps({ 'aria-label': `选择客户端 ${id}` }).props.onClick(); }); };
  const listRows = () => renderer.root.findByProps({ 'aria-label': '已保存客户端列表' }).findAllByType('tbody')[0].findAllByType('tr');
  await mount();
  assert.equal(listReads, 1);
  assert.match(markup(), /暂无已保存的客户端/);
  assert.doesNotMatch(markup(), /已保存的身份/);
  assert.deepEqual(identityReads, [], 'first list must not select a target');
  await click('创建用户');
  for (const [label, key] of [['客户端 ID', 'id'], ['显示名称', 'name'], ['显示邮箱', 'email'], ['VLESS UUID', 'vless_uuid'],
    ['HY2 认证', 'hy2_auth'], ['Xray 统计标识', 'xray_user_stat_identity']]) await edit(label, input[key]);
  failCreate = true;
  await submit('创建身份');
  assert.match(markup(), /INTERNAL_ERROR|req-failure/);
  assert.equal(control('显示名称').props.value, ' Name ');
  assert.equal(identities.size, 0);
  failCreate = false;
  await submit('创建身份');
  assert.deepEqual(identities.get(input.id), { ...input, created_at: timestamp, updated_at: timestamp });
  assert.match(markup(), /separate-stat|client\/exact/);
  assert.equal(listReads, 2, 'create success must reread the list');
  assert.deepEqual(listRows()[0].findAllByType('td').slice(0, 3).map((n) => n.children.join('')), [input.id, input.name, input.email]);
  assert.deepEqual(listRows()[0].findAllByType('td')[3].children[0].children, ['选择']);
  await edit('已保存节点', nodes[0].id);
  assert.equal(control('绑定启用状态').props.value, '');
  assert.equal(button('保存绑定').props.disabled, true);
  await submit('保存绑定');
  assert.equal(bindings.size, 0, 'unspecified Enabled must not become a saved default');
  await toggle('入站 vless', true);
  await edit('绑定启用状态', 'true');
  await submit('保存绑定');
  assert.match(markup(), /绑定已保存到中心，尚未下发/);
  assert.match(markup(), /02:03:04/);
  assert.equal(renderer.root.findAllByType('a').find(link => link.children.includes('打开内核配置并编译已保存的草稿')).props.href, `/nodes/${encodeURIComponent(nodes[0].id)}/xray`);
  await edit('已保存节点', nodes[1].id);
  assert.equal(control('绑定启用状态').props.value, '');
  assert.equal(control('入站 hy2').props.checked, false);
  await edit('绑定启用状态', 'false');
  await submit('保存绑定');
  assert.deepEqual(bindings.get(JSON.stringify([nodes[1].id, input.id])).inbound_ids, []);
  assert.equal(bindings.get(JSON.stringify([nodes[1].id, input.id])).enabled, false);
  await click('重新读取已保存的绑定');
  assert.match(markup(), /尚未核对节点应用情况/);
  assert.doesNotMatch(markup(), /this change has 尚未下发/);
  await edit('已保存节点', nodes[0].id);
  assert.equal(control('入站 vless').props.checked, true);
  assert.equal(control('绑定启用状态').props.value, 'true');
  await edit('绑定启用状态', 'false');
  failSave = true;
  await submit('保存绑定');
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(control('入站 vless').props.checked, true);
  assert.match(markup(), /INTERNAL_ERROR|req-failure/);
  assert.doesNotMatch(markup(), /Central 绑定 saved/);
  failSave = false;
  deferSave = true;
  await act(async () => { void renderer.root.findByProps({ 'aria-label': '保存绑定' }).props.onSubmit({ preventDefault() {} }); });
  await edit('已保存节点', nodes[1].id);
  await act(async () => { finishSave(); });
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(control('入站 hy2').props.checked, false);
  assert.doesNotMatch(markup(), /Central 绑定 saved|入站 vless/);
  deferDraft = true;
  await edit('已保存节点', nodes[0].id);
  await edit('已保存节点', nodes[1].id);
  await act(async () => { finishDraft(); });
  assert.equal(control('入站 hy2').props.checked, false);
  assert.doesNotMatch(markup(), /入站 vless/);
  deferIdentity = true;
  await act(async () => { void renderer.root.findByProps({ 'aria-label': '读取身份' }).props.onSubmit({ preventDefault() {} }); });
  await edit('完整客户端 ID', 'missing');
  await act(async () => { finishIdentity(); });
  assert.doesNotMatch(markup(), /已保存的身份|Save 绑定/);
  await submit('读取身份');
  assert.match(markup(), /NOT_FOUND|req-failure/);
  await click('刷新客户端列表');
  assert.match(markup(), /NOT_FOUND|req-failure/, 'list refresh preserves identity errors');
  await act(async () => { renderer.unmount(); });
  await mount();
  await edit('完整客户端 ID', input.id);
  await submit('读取身份');
  await edit('已保存节点', nodes[1].id);
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(control('入站 hy2').props.checked, false);
  assert.match(markup(), /尚未核对节点应用情况/);
  assert.doesNotMatch(markup(), /this change has 尚未下发|old-applied/);
  assert.equal(bindings.size, 2);
  // Create a second explicit identity, then choose each stable ID through Get.
  await click('创建用户');
  await edit('显示邮箱', 'sample@test');
  await edit('客户端 ID', 'zulu');
  await edit('显示名称', 'Zulu');
  await submit('创建身份');
  assert.equal(listRows().length, 2);
  await select(input.id);
  assert.equal(identityReads.at(-1), input.id);
  assert.equal(policyReads.at(-1), input.id);
  assert.equal(control('客户端额度 B（字节）').props.value, '111');
  await edit('已保存节点', nodes[0].id);
  await edit('绑定启用状态', 'false');
  await edit('客户端额度 B（字节）', '999');
  await edit('启用客户端额度 B', 'false');
  await edit('客户端额度 B 到期时间', '2026-12-31T00:00:00.123456789Z');
  const trafficBefore = trafficReads;
  const identityBefore = identityReads.length, policyBefore = policyReads.length;
  await click('刷新账本');
  assert.equal(trafficReads, trafficBefore + 1);
  assert.equal(identityReads.length, identityBefore);
  assert.equal(policyReads.length, policyBefore);
  failTraffic = true;
  await click('刷新账本');
  assert.match(markup(), /账本读取失败/);
  assert.equal(control('完整客户端 ID').props.value, input.id);
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(control('客户端额度 B（字节）').props.value, '999');
  assert.equal(control('启用客户端额度 B').props.value, 'false');
  assert.equal(control('客户端额度 B 到期时间').props.value, '2026-12-31T00:00:00.123456789Z');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '创建身份' }).length, 0);
  failTraffic = false;
  const beforeRefresh = listReads;
  await click('刷新客户端列表');
  assert.equal(listReads, beforeRefresh + 1);
  assert.equal(control('完整客户端 ID').props.value, input.id);
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(control('客户端额度 B（字节）').props.value, '999');
  assert.equal(control('启用客户端额度 B').props.value, 'false');
  assert.equal(control('客户端额度 B 到期时间').props.value, '2026-12-31T00:00:00.123456789Z');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '创建身份' }).length, 0);
  failList = true;
  await click('刷新客户端列表');
  assert.match(markup(), /UNAVAILABLE|req-failure/);
  assert.doesNotMatch(markup(), /暂无已保存的客户端/);
  assert.equal(control('完整客户端 ID').props.value, input.id);
  assert.equal(control('客户端额度 B（字节）').props.value, '999');
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '创建身份' }).length, 0);
  failList = false;
  await click('刷新客户端列表');

  // Identity edits are independent of the unsaved Binding, B and creation inputs.
  const bindingsBeforeIdentity = [...bindings];
  for (const [label, value] of [['编辑显示名称', 'Updated identity'], ['编辑显示邮箱', 'updated@test'],
    ['编辑 VLESS UUID', 'updated-vless'], ['编辑 HY2 认证信息', 'updated-hy2']]) await edit(label, value);
  failUpdate = true;
  await submit('保存客户端身份');
  assert.match(markup(), /CONFLICT|req-failure/);
  assert.equal(control('编辑显示名称').props.value, 'Updated identity');
  await click('刷新客户端列表');
  assert.equal(control('编辑显示名称').props.value, 'Updated identity');
  failUpdate = false;
  const readsBeforeIdentitySave = [identityReads.length, policyReads.length, trafficReads];
  const listBeforeIdentitySave = listReads;
  await submit('保存客户端身份');
  assert.equal(identityUpdates.length, 2, 'one PATCH per explicit save');
  assert.equal(listReads, listBeforeIdentitySave + 1, 'success refreshes the original Client list');
  assert.deepEqual([identityReads.length, policyReads.length, trafficReads], readsBeforeIdentitySave, 'save cannot call loadIdentity or reset sibling workspaces');
  assert.equal(control('已保存节点').props.value, nodes[0].id);
  assert.equal(control('绑定启用状态').props.value, 'false');
  assert.equal(control('客户端额度 B（字节）').props.value, '999');
  assert.equal(control('启用客户端额度 B').props.value, 'false');
  assert.equal(control('客户端额度 B 到期时间').props.value, '2026-12-31T00:00:00.123456789Z');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '创建身份' }).length, 0, 'creation form remains independent');
  assert.deepEqual([...bindings], bindingsBeforeIdentity);
  assert.match(markup(), /此次保存尚未下发/);
  assert.deepEqual(listRows()[0].findAllByType('td').slice(0, 3).map((n) => n.children.join('')), [input.id, 'Updated identity', 'updated@test']);
  const identitySection = renderer.root.findByProps({ 'aria-label': '编辑客户端身份' });
  assert.deepEqual(identitySection.findAllByType('li').map((n) => n.findByType('span').children.join('')), ['node-two', 'node/one']);
  await edit('编辑显示名称', 'Unsubmitted identity');
  await select('zulu');
  await select(input.id);
  assert.equal(control('编辑显示名称').props.value, 'Unsubmitted identity');
  failIdentity = true;
  await submit('读取身份');
  assert.doesNotMatch(markup(), /编辑所选客户端身份/);
  failIdentity = false;
  await submit('读取身份');
  assert.equal(control('编辑显示名称').props.value, 'Unsubmitted identity', 'failed read and successful reread cannot discard identity draft');
  assert.doesNotMatch(markup(), /此次保存尚未下发/, 'reread cannot cache old applied state');
  deferUpdate = true;
  await act(async () => { void renderer.root.findByProps({ 'aria-label': '保存客户端身份' }).props.onSubmit({ preventDefault() {} }); });
  await select('zulu');
  await act(async () => { finishUpdate(); });
  assert.equal(control('完整客户端 ID').props.value, 'zulu');
  assert.equal(control('编辑显示名称').props.value, 'Zulu');
  assert.doesNotMatch(markup(), /此次保存尚未下发/, 'late save cannot overwrite current target or Push explanation');
  // A delayed list cannot switch targets or reset edits while resolving.
  deferList = true;
  await act(async () => { void button('刷新客户端列表').props.onClick(); });
  assert.match(markup(), /正在读取已保存的客户端/);
  await edit('完整客户端 ID', 'zulu');
  await submit('读取身份');
  await edit('客户端额度 B（字节）', '333');
  await act(async () => { finishList(); });
  assert.equal(control('完整客户端 ID').props.value, 'zulu');
  assert.equal(control('客户端额度 B（字节）').props.value, '333');
  // Old Get and B reads cannot replace the newly selected Client.
  deferIdentity = true;
  await select(input.id);
  await select('zulu');
  await act(async () => { finishIdentity(); });
  assert.equal(control('完整客户端 ID').props.value, 'zulu');
  assert.equal(control('客户端额度 B（字节）').props.value, '222');
  deferPolicy = true;
  await select(input.id);
  await select('zulu');
  await act(async () => { finishPolicy(); });
  assert.equal(control('客户端额度 B（字节）').props.value, '222');
  // An old creation success is still a central write, but cannot change target.
  await click('创建用户');
  await edit('显示邮箱', 'sample@test');
  await edit('客户端 ID', 'late-create');
  deferCreate = true;
  await act(async () => { void renderer.root.findByProps({ 'aria-label': '创建身份' }).props.onSubmit({ preventDefault() {} }); });
  await select('zulu');
  await act(async () => { finishCreate(); });
  assert.equal(control('完整客户端 ID').props.value, 'zulu');
  assert.equal(control('客户端额度 B（字节）').props.value, '222');
  assert.doesNotMatch(markup(), /身份已保存到中心;/);
  // A newer list wins over a delayed old empty list during create readback.
  await act(async () => { renderer.unmount(); });
  const previousIdentities = [...identities];
  identities.clear();
  deferList = true;
  await mount();
  assert.match(markup(), /正在读取已保存的客户端/);
  for (const [id, saved] of previousIdentities) identities.set(id, saved);
  await click('创建用户');
  for (const [label, value] of [['客户端 ID', 'new-during-list'], ['显示名称', '新'], ['显示邮箱', 'new@test'],
    ['VLESS UUID', 'new-uuid'], ['HY2 认证', 'new-auth'], ['Xray 统计标识', 'new-stat']]) await edit(label, value);
  await submit('创建身份');
  assert.equal(listRows().length, 4);
  await act(async () => { finishList(); });
  assert.equal(listRows().length, 4, 'old empty response must not replace newer complete list');
  assert.equal(control('完整客户端 ID').props.value, 'new-during-list');
  // API replacement invalidates old list and identity responses.
  deferIdentity = true;
  await select('zulu');
  deferList = true;
  await act(async () => { void button('刷新客户端列表').props.onClick(); });
  const { unavailableApiClient } = await vite.ssrLoadModule('/src/api/unavailableApiClient.ts');
  await act(async () => { renderer.update(React.createElement(ApiProvider, { client: unavailableApiClient },
    React.createElement(MemoryRouter, { initialEntries: ['/clients'], future: { v7_startTransition: true, v7_relativeSplatPath: true } }, React.createElement(ClientsPage)))); });
  await act(async () => { finishList(); finishIdentity(); });
  assert.doesNotMatch(markup(), /已保存的身份|暂无已保存的客户端/);
  assert.equal(renderer.root.findByProps({ 'aria-label': '已保存客户端列表' }).findAllByType('tr').length, 0);
  await act(async () => { renderer.unmount(); });
  const targetKey = JSON.stringify([nodes[0].id, input.id]);
  bindings.set(targetKey, { node_id: nodes[0].id, client_id: input.id, inbound_ids: ['vless', 'retired', 'vless'], enabled: true,
    created_at: timestamp, updated_at: timestamp });
  await mount();
  await select(input.id);
  await edit('已保存节点', nodes[0].id);
  assert.equal(button('保存绑定').props.disabled, true, 'original whole Save still blocks retired references');
  await edit('客户端额度 B（字节）', '912');
  await edit('修改绑定启用状态', 'false');
  await click('保存启用状态');
  assert.deepEqual(bindingPatches.at(-1), { key: targetKey, patch: { enabled: false } });
  assert.deepEqual(bindings.get(targetKey).inbound_ids, ['vless', 'retired', 'vless']);
  assert.equal(control('客户端额度 B（字节）').props.value, '912');
  await act(async () => { renderer.root.findByProps({ 'aria-label': '移除绑定入站条目 2' }).props.onClick(); });
  await click('保存绑定入站');
  assert.deepEqual(bindingPatches.at(-1).patch, { inbound_ids: ['vless', 'vless'] });
  assert.equal(bindings.get(targetKey).enabled, false);
  failPatch = true;
  await edit('修改绑定启用状态', 'true');
  await click('保存启用状态');
  assert.equal(control('修改绑定启用状态').props.value, 'true');
  assert.match(markup(), /尚未确认保存/);
  assert.equal(bindings.get(targetKey).enabled, false);
  failPatch = false;
  deferPatch = true;
  await click('保存启用状态');
  assert.equal(button('重新读取已保存的绑定').props.disabled, true);
  assert.equal(button('保存绑定').props.disabled, true);
  await edit('已保存节点', nodes[1].id);
  await edit('已保存节点', nodes[0].id);
  await act(async () => { finishPatch(); });
  assert.doesNotMatch(markup(), /绑定已保存到中心/, 'ABA must not restore a late Save receipt');
  console.log('ClientsPage public interaction test: PASS (HTTP boundary fixtures; persistence/compiler proved separately by production Go integration)');
} finally {
  if (renderer) await act(async () => { renderer.unmount(); });
  globalThis.fetch = originalFetch;
  await vite.close();
}
