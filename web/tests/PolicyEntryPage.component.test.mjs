import assert from 'node:assert/strict';
import { fileURLToPath } from 'node:url';
import React from 'react';
import { MemoryRouter, Route, Routes } from 'react-router-dom';
import { act, create } from 'react-test-renderer';
import { createServer } from 'vite';

const vite = await createServer({ root: fileURLToPath(new URL('..', import.meta.url)), server: { middlewareMode: true }, optimizeDeps: { noDiscovery: true, include: [] }, appType: 'custom' });
const originalFetch = globalThis.fetch;
let renderer;
try {
  globalThis.IS_REACT_ACT_ENVIRONMENT = true;
  const { NodesPage } = await vite.ssrLoadModule('/src/pages/NodesPage.tsx');
  const { ClientsPage } = await vite.ssrLoadModule('/src/pages/ClientsPage.tsx');
  const { DeploymentsPage } = await vite.ssrLoadModule('/src/pages/DeploymentsPage.tsx');
  const { ApiProvider } = await vite.ssrLoadModule('/src/api/context.tsx');
  const { restApiClient } = await vite.ssrLoadModule('/src/api/restApiClient.ts');
  const timestamp = '2026-10-03T01:02:03.123456789Z';
  const response = (data, status = 200) => new Response(JSON.stringify({ ok: true, request_id: 'policy-test', data }), { status });
  const absent = () => new Response(JSON.stringify({ ok: false, request_id: 'policy-test', error: { code: 'NOT_FOUND', message: 'policy absent' } }), { status: 404 });
  const nodes = ['one', 'two', 'partial-node', 'unmatched-node', 'missing-node'].map((id) => ({ id, alias: id, host: 'example.test', ssh_port: 22, credential_id: 'fixture', created_at: timestamp, updated_at: timestamp }));
  const identity = { id: 'client', name: 'Client', email: 'display@example.test', vless_uuid: 'fixture', hy2_auth: 'fixture', xray_user_stat_identity: 'stat', created_at: timestamp, updated_at: timestamp };
  // Constructed REST replies for the normal pages. No Controller or Node runs in this test.
  const policyId = 'a'.repeat(64);
  const reviewDigest = 'b'.repeat(64);
  const syncError = { code: 'traffic.policy_sync_failed', message: 'policy synchronization failed' };
  const sourceReceipt = (nodeId) => ({
    node_id: nodeId, policy_id: policyId, saved: true, applicability: 'unknown', execution: 'unavailable',
    enforcement: null, recovery: null, failure_phase: 'source',
  });
  const aPatch = '{"quota_bytes":9223372036854775807,"node_usage_mode":"sum_in_out"}';
  const aPlan = '{"kind":"fixed","first_reset_at":"2030-01-02T03:04:05Z","interval_seconds":97}';
  let expectedAPatch = `${aPatch.slice(0, -1)},"reset_policy":${aPlan}}`;
  let nodeReceipt = sourceReceipt('one');
  const expiresAt = '2030-01-02T03:04:05.123456789Z';
  const clientSync = (targets, phase) => ({ client_id: 'client', policy_id: policyId, nodes: targets, ...(phase ? { failure_phase: phase } : {}) });
  const clientSource = { node_id: 'two', received: { ...sourceReceipt('two'), client_id: 'client' }, transport_error: 'eligibility.transport_failed' };
  const eligibility = { eligible: false, reason: 'disabled', expires_at: expiresAt };
  const history = {
    client_id: 'client', center_b: { value: eligibility, unknown_reason: null, read_at: timestamp }, current_target_node_ids: ['two'],
    last_attempt: {
      attempt_id: 'previous-attempt', attempted_at: timestamp, eligibility: { client_id: 'client', policy_id: policyId, ...eligibility },
      target_node_ids: ['two'], sync: clientSync([clientSource], 'synchronize'), sync_recorded_at: timestamp, sync_error: syncError,
    },
    eligibility_comparison: 'same', targets_comparison: 'same', read_at: timestamp,
  };
  let bSync = clientSync([]);
  let automaticRead;
  const acceptedTask = { id: 'accepted-task', node_id: 'two', kind: 'node.push', status: 'queued', phase: '', progress: 0, payload: {}, created_at: timestamp, updated_at: timestamp };
  const calls = [];
  let delay = false, finish;
  globalThis.fetch = async (path, options) => {
    calls.push([path, options]);
    if (path === '/api/v1/nodes') return response(nodes);
    if (path === '/api/v1/credentials' || path === '/api/v1/dashboard/nodes') return response([]);
    if (options.method === 'GET' && nodes.some(node => path === '/api/v1/nodes/' + node.id + '/onboarding/password-policy')) {
      return response({ workspace: true, original: null, latest: null, can_continue: false });
    }
    const listedNode = nodes.find(node => path === '/api/v1/nodes/' + node.id);
    if (options.method === 'GET' && listedNode) return response({ node: listedNode, observation: null, read_at: timestamp });
    if (path === '/api/v1/clients/client') return response(identity);
    if (path === '/api/v1/clients/client/traffic/sync') return response(history);
    if (options.method === 'GET' && path === '/api/v1/clients/client/traffic-policy' && automaticRead) {
      const current = automaticRead;
      automaticRead = undefined;
      return current;
    }
    if (options.method === 'GET' && path.endsWith('/traffic-policy')) return absent();
    if (options.method === 'PATCH' && path === '/api/v1/nodes/one/traffic-policy') {
      assert.equal(options.body, expectedAPatch);
      const sync = { node_id: 'one', policy_id: policyId, received: nodeReceipt, transport_error: 'policy.transport_failed' };
      const raw = `{"ok":true,"request_id":"policy-test","data":{"saved":true,"policy":{"node_id":"one",${aPatch.slice(1, -1)},"reset_policy":${aPlan}},"sync":${JSON.stringify(sync)},"sync_error":${JSON.stringify(syncError)}}}`;
      if (delay) return new Promise((resolve) => { finish = () => resolve(new Response(raw)); });
      return new Response(raw);
    }
    if (options.method === 'PATCH' && path === '/api/v1/clients/client/traffic-policy') {
      const input = JSON.parse(options.body);
      assert.deepEqual(input, { quota_bytes: 0, enabled: false, expires_at: expiresAt });
      const policy = { client_id: 'client', reset_policy: null, ...input };
      automaticRead = response(policy);
      return response({ saved: true, policy, sync: bSync, ...(bSync.failure_phase ? { sync_error: syncError } : {}) });
    }
    if (options.method === 'GET' && path === '/api/v1/tasks?limit=20') return response([]);
    if (options.method === 'GET' && path === '/api/v1/nodes/two/push/review') {
      return response({ node_id: 'two', core_type: 'xray', target_version: '26.7.28', json: { inbounds: [] }, digest: reviewDigest });
    }
    if (options.method === 'POST' && path === '/api/v1/nodes/two/push/confirm') {
      assert.deepEqual(JSON.parse(options.body), { digest: reviewDigest });
      return response(acceptedTask, 202);
    }
    if (options.method === 'GET' && path === '/api/v1/tasks/accepted-task') return response({ ...acceptedTask, status: 'succeeded', phase: 'applied', progress: 100 });
    throw new Error(`unexpected ${path}`);
  };
  const mount = async (path) => act(async () => {
    const routes = React.createElement(Routes, null,
      React.createElement(Route, { path: '/nodes', element: React.createElement(NodesPage) }),
      React.createElement(Route, { path: '/clients', element: React.createElement(ClientsPage) }),
      React.createElement(Route, { path: '/deployments', element: React.createElement(DeploymentsPage) }),
    );
    renderer = create(React.createElement(MemoryRouter, { initialEntries: [path] }, React.createElement(ApiProvider, { client: restApiClient }, routes)));
  });
  const text = () => JSON.stringify(renderer.toJSON());
  const content = (entry) => typeof entry === 'string' ? entry : entry.children.map(content).join('');
  const button = (label) => renderer.root.findAllByType('button').find((b) => b.children.join('') === label);
  const field = (label) => renderer.root.findByProps({ 'aria-label': label });
  const result = () => field('策略同步结果');
  const row = (nodeId) => result().findAllByType('li').find((entry) => content(entry.findByType('strong')) === nodeId);
  const links = (entry) => entry.findAllByType('a').map((link) => link.props.href);
  const expectSourceGuidance = (entry, nodeId) => {
    assert.match(content(entry), /业务配置来源核对失败/);
    assert.match(content(entry), /如果这个节点从未成功下发过业务配置.*部署应用.*核对机器、内核版本和最终配置.*确认应用到此节点.*刷新.*原任务详情与日志/);
    assert.match(content(entry), /如果此前已成功下发.*任务记录.*部署结果和运行版本.*本次执行与恢复报告/);
    assert.deepEqual(links(entry), ['/deployments?node_id=' + nodeId, '/tasks', '/tasks']);
    assert.doesNotMatch(content(entry), /测试 SSH 连接/);
  };
  const change = async (label, value) => act(async () => field(label).props.onChange({ target: { value } }));
  const submit = async (label) => act(async () => field(label).props.onSubmit({ preventDefault() {} }));
  const openNodeQuota = async id => {
    const target = renderer.root.findAllByType('tr').find(entry => entry.findAllByType('a').some(link => link.props.id === 'fleet-' + id));
    const open = target.findAllByType('button').find(action => action.children.join('') === '设置节点额度');
    assert.equal(open.props.disabled, false);
    await act(async () => open.props.onClick());
  };
  await mount('/nodes');
  await openNodeQuota('one');
  assert.equal(field('节点计量方式').props.value, '');
  await change('节点额度 A（字节）', '9223372036854775807');
  assert.equal(button('保存并同步策略').props.disabled, true);
  await change('节点计量方式', 'sum_in_out');
  await act(async () => field('启用自动周期').props.onChange({ target: { checked: true } }));
  await change('首次重置 UTC', '2030-01-02T03:04:05Z');
  await change('固定间隔秒', '97');
  await submit('保存节点额度 A');
  assert.match(text(), /中心已保存/);
  assert.match(content(row('one')), /节点 已保存 · 适用：未知 · 执行：不可用.*失败阶段：核对业务配置来源.*policy\.transport_failed/s);
  assert.match(content(result()), /traffic\.policy_sync_failed/);
  expectSourceGuidance(row('one'), 'one');
  await change('节点额度 A（字节）', '9223372036854775807');
  assert.doesNotMatch(text(), /中心已保存/);
  expectedAPatch = aPatch;
  nodeReceipt = null;
  await submit('保存节点额度 A');
  assert.match(content(result()), /中心已保存.*中心自动周期：fixed · 首 UTC 2030-01-02T03:04:05Z · 间隔 97 秒.*traffic\.policy_sync_failed/);
  assert.match(content(row('one')), /远端回执未知，不能确认节点保存或执行。.*policy\.transport_failed.*测试 SSH 连接.*检查该节点的管理组件/);
  assert.doesNotMatch(content(result()), /节点已保存回执|节点 已保存|从未成功下发/);
  assert.deepEqual(links(row('one')), ['/nodes']);
  delay = true;
  await act(async () => { void field('保存节点额度 A').props.onSubmit({ preventDefault() {} }); });
  await openNodeQuota('two');
  await act(async () => finish());
  assert.doesNotMatch(text(), /中心已保存/);
  assert.equal(field('节点额度 A（字节）').props.value, '');
  await act(async () => renderer.unmount());
  await mount('/clients');
  await change('完整客户端 ID', 'client');
  await submit('读取身份');
  assert.equal(field('启用客户端额度 B').props.value, '');
  assert.equal(button('保存并同步策略').props.disabled, true);
  const fillB = async () => {
    await change('客户端额度 B（字节）', '0');
    await change('启用客户端额度 B', 'false');
    await change('客户端额度 B 到期时间', expiresAt);
  };
  await fillB();
  const beforeBSave = calls.length;
  await submit('保存客户端额度 B');
  assert.deepEqual(calls.slice(beforeBSave).map(([path, options]) => [options.method, path]), [
    ['PATCH', '/api/v1/clients/client/traffic-policy'], ['GET', '/api/v1/clients/client/traffic-policy'],
  ]);
  assert.match(text(), /中心策略已重新读取。下方同步结果对应本次保存。/);
  assert.match(content(result()), /中心已保存，暂无绑定节点，未执行/);
  await act(async () => button('重新读取中心 B').props.onClick());
  assert.equal(renderer.root.findAllByProps({ 'aria-label': '策略同步结果' }).length, 0);
  await fillB();
  bSync = clientSync([], 'bindings');
  await submit('保存客户端额度 B');
  assert.match(content(result()), /中心已保存额度 B.*traffic\.policy_sync_failed.*同步失败阶段：读取节点绑定.*目标节点未确认，执行未知/);
  assert.doesNotMatch(content(result()), /暂无绑定节点/);
  assert.deepEqual(links(result()), []);

  const enforcement = { node_id: 'one', revision_id: 'revision', core_type: 'xray', core_boot_id: 'boot', complete: true, core_rebuilt: false, config_replaced: false, actions: [], recorded: [] };
  const partial = { ...enforcement, node_id: 'partial-node', complete: false, config_replaced: true };
  const recovery = { restored: false, enforcement: partial, failure_phase: 'enforcement' };
  const target = (nodeId, receipt) => ({ node_id: nodeId, received: { ...sourceReceipt(nodeId), client_id: 'client', failure_phase: '', ...receipt } });
  bSync = clientSync([
    target('one', { applicability: 'applicable', execution: 'complete', enforcement }),
    clientSource,
    { ...target('partial-node', { applicability: 'applicable', execution: 'partial', recovery, failure_phase: 'recovery' }), transport_error: 'eligibility.transport_failed' },
    target('unmatched-node', { applicability: 'not_applicable', execution: 'not_applicable' }),
    { node_id: 'missing-node', received: null, transport_error: 'eligibility.protocol_failed' },
  ], 'synchronize');
  await submit('保存客户端额度 B');
  assert.match(content(result()), /中心已保存额度 B.*traffic\.policy_sync_failed.*同步失败阶段：同步客户端资格到节点/);
  assert.match(content(row('two')), /节点 已保存客户端资格.*执行：不可用.*eligibility\.transport_failed/s);
  expectSourceGuidance(row('two'), 'two');
  assert.match(content(row('one')), /节点 已保存客户端资格.*本次限制执行完成/);
  assert.deepEqual(links(row('one')), []);
  assert.match(content(row('partial-node')), /执行：部分完成.*失败阶段：恢复运行配置.*eligibility\.transport_failed.*请核对该节点的失败阶段/s);
  assert.deepEqual(JSON.parse(content(row('partial-node').findByType('pre'))), { enforcement: null, recovery });
  assert.deepEqual(links(row('partial-node')), []);
  assert.match(content(row('unmatched-node')), /不适用.*已保存资格，当前配置没有该成员/);
  assert.deepEqual(links(row('unmatched-node')), []);
  assert.match(content(row('missing-node')), /远端回执未知.*eligibility\.protocol_failed.*测试 SSH 连接/);
  assert.deepEqual(links(row('missing-node')), ['/nodes']);
  const historyPanel = field('最近成功登记的历史尝试');
  assert.match(content(historyPanel), /节点 已保存 · 适用：未知 · 执行：不可用.*失败阶段：来源.*远端传输\/协议错误：eligibility\.transport_failed/s);
  assert.deepEqual(links(historyPanel), []);

  assert.equal(calls.filter(([path, options]) => options.method === 'PATCH' && path.includes('/clients/')).length, 3);
  assert.ok(calls.every(([, options]) => options.method !== 'POST'));
  const beforeNavigation = calls.length;
  const deploymentLink = row('two').findByProps({ href: '/deployments?node_id=two' });
  await act(async () => deploymentLink.props.onClick({ button: 0, preventDefault() {} }));
  const selector = renderer.root.findByProps({ id: 'deployment-node' });
  assert.equal(selector.props.value, 'two');
  await act(async () => button('核对下发配置').props.onClick());
  assert.match(content(field('快速部署核对')), /two.*xray 26.7.28/s);
  assert.ok(calls.slice(beforeNavigation).every(([, options]) => options.method === 'GET'));
  await act(async () => button('确认应用到此节点').props.onClick());
  assert.match(content(field('配置下发任务 accepted-task')), /下发请求已受理，尚未确认应用成功/);
  await act(async () => button('刷新').props.onClick());
  assert.deepEqual(calls.slice(beforeNavigation + 1).map(([path, options]) => [options.method, path]), [
    ['GET', '/api/v1/tasks?limit=20'], ['GET', '/api/v1/nodes/two/push/review'],
    ['POST', '/api/v1/nodes/two/push/confirm'], ['GET', '/api/v1/tasks?limit=20'], ['GET', '/api/v1/tasks/accepted-task'],
  ]);
  assert.match(content(field('配置下发任务 accepted-task')), /配置已应用/);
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
