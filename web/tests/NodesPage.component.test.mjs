import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true, hmr: false }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const timestamp = '2026-10-03T01:02:03Z';
  const credential = { id: 'credential/one', name: 'private', type: 'private_key', updated_at: timestamp };
  const first = { id: 'node/one', alias: 'one', host: 'saved.example', ssh_port: 2222, credential_id: credential.id, created_at: timestamp, updated_at: timestamp };
  const second = { ...first, id: 'node/two', alias: 'two' };
  let nodes = [second];
  const trusted = { endpoint: null, algorithm: 'ssh-ed25519', fingerprint: 'SHA256:old', version: '9007199254740993', confirmed: false };
  const observed = { endpoint: 'saved.example:2222', algorithm: 'ssh-ed25519', fingerprint: 'SHA256:new' };
  const details = { type: 'ssh_trust_confirmation_required', node_id: first.id, trusted, observed };
  let conflict = true, failCredential = true, finishTest;
  let delayed = false, failTask = false, finishSave, delayedSave = false;
  let task = { id: 'task/exact', kind: 'node.bootstrap', node_id: first.id, status: 'queued', phase: 'queued', progress: 0, payload: { opaque: true }, created_at: timestamp, updated_at: timestamp };
  const calls = [];
  const response = (data, status = 200) => new Response(JSON.stringify({ ok: true, request_id: 'success', data }), { status });
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/credentials') {
      if (options.method === 'GET') return response(failCredential ? [] : [credential]);
      if (failCredential) return new Response(JSON.stringify({ ok: false, request_id: 'credential-failure', error: { code: 'UNAVAILABLE', message: 'save failed' } }), { status: 503 });
      return response(credential);
    }
    if (path === '/api/v1/nodes') {
      if (options.method === 'GET') return response(nodes);
      nodes = [first, second];
      return response({ ID: first.id, Alias: first.alias, Host: first.host, SSHPort: first.ssh_port, CredentialID: first.credential_id, CreatedAt: timestamp, UpdatedAt: timestamp });
    }
    if (options.method === 'PATCH') {
      if (delayedSave) return new Promise(resolve => { finishSave = resolve; });
      const patch = JSON.parse(options.body);
      nodes = nodes.map(n => n.id === first.id ? { ...n, ...patch } : n);
      const n = nodes.find(n => n.id === first.id);
      return response({ ID: n.id, Alias: n.alias, Host: n.host, SSHPort: n.ssh_port, CredentialID: n.credential_id, CreatedAt: timestamp, UpdatedAt: timestamp });
    }
    if (path.endsWith('/test-ssh')) {
      if (delayed) return new Promise((resolve) => { finishTest = () => resolve(response({ dns: true, connect: true, auth: true, command: true, uname: 'late Linux', os_release: 'debian' })); });
      if (conflict) return new Response(JSON.stringify({ ok: false, request_id: 'trust-request', error: { code: 'CONFLICT', message: 'confirm trust', details } }), { status: 409 });
      return response({ dns: true, connect: true, auth: true, command: true, uname: 'Linux', os_release: 'debian' });
    }
    if (path.endsWith('/confirm')) { conflict = false; return response({ node_id: first.id, trusted: { ...trusted, ...observed, version: '9007199254740994', confirmed: true } }); }
    if (path.endsWith('/bootstrap')) return response(task, 202);
    assert.equal(path, '/api/v1/tasks/task%2Fexact');
    if (failTask) return new Response(JSON.stringify({ ok: false, request_id: 'task-failure', error: { code: 'UNAVAILABLE', message: 'read failed' } }), { status: 503 });
    return response(task);
  };
  const markup = () => JSON.stringify(renderer.toJSON());
  const control = (label) => renderer.root.findByProps({ 'aria-label': label });
  const button = (label) => renderer.root.findAllByType('button').find((b) => b.children.includes(label));
  const change = async (label, value) => { await act(async () => { control(label).props.onChange({ target: { value } }); }); };
  const click = async (label) => { assert.notEqual(button(label).props.disabled, true); await act(async () => { await button(label).props.onClick(); }); };
  await act(async () => { renderer = create(React.createElement(ApiProvider, { client: restApiClient }, React.createElement(NodesPage))); });
  assert.equal(calls.length, 3); // list plus two independent safe credential consumers
  await change('凭据名称', 'private'); await change('凭据类型', 'private_key'); await change('SSH 用户名', 'root'); await change('SSH secret', 'UTF-8 私钥\nline');
  await click('保存新凭据');
  assert.equal(control('SSH secret').props.value, 'UTF-8 私钥\nline');
  assert.match(markup(), /credential-failure|UNAVAILABLE/);
  failCredential = false; await click('保存新凭据');
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { name: 'private', type: 'private_key', username: 'root', secret: 'UTF-8 私钥\nline' });
  assert.equal(control('SSH secret').props.value, '');
  await change('Node 名称', 'one'); await change('SSH 地址', first.host); await change('SSH 端口', '2222');
  await click('创建 Node');
  assert.deepEqual(JSON.parse(calls.find(([p,o]) => p === '/api/v1/nodes' && o.method === 'POST')[1].body), { alias: 'one', host: first.host, port: 2222, credential: credential.id });
  assert.equal(control('管理已有 Node').props.value, first.id);
  await change('SSH 地址', 'unsaved.example'); // Existing management still uses saved Node.
  await click('测试 SSH（fresh）');
  assert.match(markup(), /旧地址未记录|SHA256:old|SHA256:new/);
  const beforeCancel = calls.length;
  await click('取消确认'); assert.equal(calls.length, beforeCancel);
  await click('测试 SSH（fresh）');
  const beforeConfirm = calls.length;
  await click('确认此主机密钥');
  assert.equal(calls.length, beforeConfirm + 1); // no automatic test/install
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { expected_version: trusted.version, ...observed });
  assert.match(markup(), /信任已保存，请再次测试 SSH/);
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  await click('测试 SSH（fresh）');
  await change('Node release', 'v0.1.3'); await change('Core type', 'xray'); await change('Core version', '26.7.28');
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  await change('Core API 地址', '127.0.0.1:19085');
  const beforeBootstrap = calls.length;
  await click('开始 Bootstrap'); assert.equal(calls.length, beforeBootstrap + 1);
  assert.deepEqual(JSON.parse(calls.at(-1)[1].body), { node_release: 'v0.1.3', core: { type: 'xray', version: '26.7.28', api_address: '127.0.0.1:19085' } });
  assert.doesNotMatch(markup(), /本次管理基础安装完成（managed）/);
  task = { ...task, status: 'failed', phase: 'unknown', payload: { outcome: 'unknown' } };
  await click('读取本次 Task'); assert.match(markup(), /结果未知；不要自动重放安装/);
  task = { ...task, status: 'failed', phase: 'probe' }; await click('读取本次 Task'); assert.match(markup(), /本次安装失败/);
  task = { ...task, status: 'succeeded', phase: 'completed' }; await click('读取本次 Task'); assert.match(markup(), /本次管理基础安装完成（managed）/);
  const beforeEdit = calls.length;
  await change('Core API 地址', '127.0.0.1:19086');
  assert.equal(calls.length, beforeEdit);
  assert.doesNotMatch(markup(), /本次管理基础安装完成（managed）/);
  assert.match(markup(), /task\/exact/);
  await click('读取本次 Task'); assert.match(markup(), /本次管理基础安装完成（managed）/);
  failTask = true; await click('读取本次 Task');
  assert.doesNotMatch(markup(), /本次管理基础安装完成（managed）/);
  assert.match(markup(), /task-failure/);
  failTask = false;
  // Existing accepted Task stays on its original Node after metadata Saves.
  await click('编辑此 Node');
  assert.equal(button('测试 SSH（fresh）').props.disabled, true);
  await change('编辑 Node 名称', 'saved alias'); await click('保存 Node 修改');
  assert.match(markup(), /管理目标：.*saved alias/);
  assert.match(markup(), /task\/exact/);
  assert.equal(control('Core API 地址').props.value, '127.0.0.1:19086');
  await click('测试 SSH（fresh）');
  conflict = true; await click('测试 SSH（fresh）'); assert.match(markup(), /SHA256:new/);
  await click('编辑此 Node'); await change('编辑 SSH 地址', 'changed.example'); await click('保存 Node 修改');
  assert.doesNotMatch(markup(), /SHA256:new|SSH 测试完成/);
  assert.equal(control('Core API 地址').props.value, '');
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  assert.match(markup(), /task\/exact/);
  // A late request cannot attach its result to a different selected Node.
  delayed = true;
  let pending;
  await act(async () => { pending = button('测试 SSH（fresh）').props.onClick(); });
  assert.equal(button('编辑此 Node').props.disabled, true);
  await change('管理已有 Node', second.id);
  await act(async () => { finishTest(); await pending; });
  assert.doesNotMatch(markup(), /late Linux|本次管理基础安装完成（managed）/);
  assert.equal(button('开始 Bootstrap').props.disabled, true);
  assert.match(markup(), /task\/exact|原目标/);
  assert.equal(calls.filter(([p]) => p.endsWith('/bootstrap')).length, 1);
  // Actual page Refresh invalidates the editor while a server Save is in flight.
  delayedSave = true; await change('管理已有 Node', first.id); await click('编辑此 Node');
  await change('编辑 Node 名称', 'late save');
  await act(async () => { button('保存 Node 修改').props.onClick(); });
  await click('刷新 Node 列表');
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '编辑已有 Node' }).length, 0);
  await click('编辑此 Node'); await change('编辑 Node 名称', 'new edit');
  await act(async () => finishSave(response({ ID: first.id, Alias: 'late save', Host: 'old', SSHPort: 22, CredentialID: credential.id, CreatedAt: timestamp, UpdatedAt: timestamp })));
  assert.equal(control('编辑 Node 名称').props.value, 'new edit');
  assert.doesNotMatch(markup(), /管理目标：.*late save/);
  await click('取消 Node 编辑');
  // ApiClient replacement reads its real list and discards old edit/credential response.
  const alternateNode = { id: 'alternate', alias: 'alternate', host: 'alternate', sshPort: 24, credentialId: credential.id, createdAt: timestamp, updatedAt: timestamp };
  const alternate = { ...restApiClient, kind: 'rest', listNodes: async () => ({ ok: true, value: [alternateNode] }), listCredentials: async () => ({ ok: true, value: [credential] }) };
  await act(async () => renderer.update(React.createElement(ApiProvider, { client: alternate }, React.createElement(NodesPage))));
  assert.match(markup(), /alternate/); assert.doesNotMatch(markup(), /saved alias/);

  console.log('NodesPage component: PASS (exact wire, errors, confirmation/retest, manual Task, target switch)');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  await vite.close();
}
