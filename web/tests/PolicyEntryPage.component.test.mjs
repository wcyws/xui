import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ClientsPage } = await vite.ssrLoadModule('/src/pages/ClientsPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const timestamp = '2026-10-03T01:02:03.123456789Z';
  const response = (data) => new Response(JSON.stringify({ ok: true, request_id: 'policy-test', data }));
  const absent = () => new Response(JSON.stringify({ ok: false, request_id: 'policy-test', error: { code: 'NOT_FOUND', message: 'policy absent' } }), { status: 404 });
  const nodes = ['one', 'two'].map((id) => ({ id, alias: id, host: 'example.test', ssh_port: 22, credential_id: 'fixture', created_at: timestamp, updated_at: timestamp }));
  const identity = { id: 'client', name: 'Client', email: 'display@example.test', vless_uuid: 'fixture', hy2_auth: 'fixture', xray_user_stat_identity: 'stat', created_at: timestamp, updated_at: timestamp };
  const calls = [];
  let delay = false, finish;
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/nodes') return response(nodes);
    if (path === '/api/v1/clients/client') return response(identity);
    if (options.method === 'GET' && path.endsWith('/traffic-policy')) return absent();
    if (options.method === 'PATCH' && path.includes('/nodes/')) {
      assert.equal(options.body, '{"quota_bytes":9223372036854775807,"node_usage_mode":"sum_in_out"}');
      const raw = '{"ok":true,"request_id":"policy-test","data":{"saved":true,"policy":{"node_id":"one","quota_bytes":9223372036854775807,"node_usage_mode":"sum_in_out"},"sync":{"node_id":"one","policy_id":"id","received":{"node_id":"one","policy_id":"id","saved":true,"applicability":"unknown","execution":"unavailable","enforcement":null,"recovery":null,"failure_phase":"source"}},"sync_error":{"code":"traffic.policy_sync_failed","message":"policy synchronization failed"}}}';
      if (delay) return new Promise((resolve) => { finish = () => resolve(new Response(raw)); });
      return new Response(raw);
    }
    if (options.method === 'PATCH' && path.includes('/clients/')) {
      const input = JSON.parse(options.body);
      assert.equal(input.enabled, false);
      assert.equal(input.expires_at, '2030-01-02T03:04:05.123456789Z');
      return response({ saved: true, policy: { client_id: 'client', reset_policy:null, ...input }, sync: { client_id: 'client', policy_id: 'id', nodes: [] } });
    }
    throw new Error(`unexpected ${path}`);
  };
  const mount = async (Page) => act(async () => { renderer = create(React.createElement(MemoryRouter, null, React.createElement(ApiProvider, { client: restApiClient }, React.createElement(Page)))); });
  const text = () => JSON.stringify(renderer.toJSON());
  const button = (label) => renderer.root.findAllByType('button').find((b) => b.children.join('') === label);
  const field = (label) => renderer.root.findByProps({ 'aria-label': label });
  const change = async (label, value) => act(async () => field(label).props.onChange({ target: { value } }));
  const submit = async (label) => act(async () => field(label).props.onSubmit({ preventDefault() {} }));
  await mount(NodesPage);
  await act(async () => button('设置节点额度 · one').props.onClick());
  assert.equal(field('节点计量方式').props.value, '');
  await change('节点额度 A（字节）', '9223372036854775807');
  assert.equal(button('保存并同步策略').props.disabled, true);
  await change('节点计量方式', 'sum_in_out');
  await submit('保存节点额度 A');
  assert.match(text(), /中心已保存/);
  assert.match(text(), /尚未确认本次限制执行完成/);
  assert.match(text(), /来源/);
  await change('节点额度 A（字节）', '9223372036854775807');
  assert.doesNotMatch(text(), /中心已保存/);
  delay = true;
  await act(async () => { void field('保存节点额度 A').props.onSubmit({ preventDefault() {} }); });
  await act(async () => button('设置节点额度 · two').props.onClick());
  await act(async () => finish());
  assert.doesNotMatch(text(), /中心已保存/);
  assert.equal(field('节点额度 A（字节）').props.value, '');
  await act(async () => renderer.unmount());
  await mount(ClientsPage);
  await change('完整客户端 ID', 'client');
  await submit('读取身份');
  assert.equal(field('启用客户端额度 B').props.value, '');
  assert.equal(button('保存并同步策略').props.disabled, true);
  await change('客户端额度 B（字节）', '0');
  await change('启用客户端额度 B', 'false');
  await change('客户端额度 B 到期时间', '2030-01-02T03:04:05.123456789Z');
  await submit('保存客户端额度 B');
  assert.match(text(), /中心已保存，暂无绑定节点，未执行/);
  await act(async () => button('重新读取中心 B').props.onClick());
  assert.doesNotMatch(text(), /中心已保存/);
  assert.equal(calls.filter(([path, options]) => options.method === 'PATCH' && path.includes('/clients/')).length, 1);
  assert.ok(calls.every(([path]) => !path.includes('/push')));
  const {testClientCycleREST}=await vite.ssrLoadModule('/src/api/client-cycle.test.ts');
  await testClientCycleREST(assert);
  const {testClientCyclePanel}=await vite.ssrLoadModule('/src/features/traffic/ClientCyclePanel.test.tsx');
  await testClientCyclePanel(assert);
  console.log('PolicyEntryPage / ClientCycle REST and component tests: PASS');
} finally {
  if (renderer) await act(async () => renderer.unmount());
  globalThis.fetch = originalFetch;
  await vite.close();
}
